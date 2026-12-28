package addressbook

import (
	"archive/zip"
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SourceURL is the open data set "Gebäudereferenzen" of Geobasis NRW
// (licence dl-de/zero-2-0).
const SourceURL = "https://www.opengeodata.nrw.de/produkte/geobasis/lk/akt/gebref_txt/gebref_EPSG25832_ASCII.zip"

const (
	sourceFile = "gebref.txt"
	// MinAddresses guards against a truncated file; the register held 4.5
	// million addresses in October 2026.
	MinAddresses = 4_000_000

	fieldCount = 21
	fieldPlace = 10
	fieldRoad  = 14
	fieldHouse = 15
	fieldExtra = 16
	fieldEast  = 18
	fieldNorth = 19
	fieldDate  = 20
)

// Summary describes a loaded register.
type Summary struct {
	Addresses, Streets int
	DataDate           string
}

// Fresh reports whether the register was loaded within maxAge.
func Fresh(ctx context.Context, q Querier, maxAge time.Duration) (bool, error) {
	var fresh bool
	err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM address_register_state WHERE loaded_at > $1)`,
		time.Now().Add(-maxAge)).Scan(&fresh)
	return fresh, err
}

// Download stores the archive at url in a temporary file. The request carries
// nothing but the address of the file.
func Download(ctx context.Context, url string) (path string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download: status %d", resp.StatusCode)
	}
	f, err := os.CreateTemp("", "gebref-*.zip")
	if err != nil {
		return "", err
	}
	_, err = io.Copy(f, resp.Body)
	if err = errors.Join(err, f.Close()); err != nil {
		_ = os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// LoadArchive replaces the register with the content of the downloaded archive.
func LoadArchive(ctx context.Context, pool *pgxpool.Pool, path string, minAddresses int) (Summary, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return Summary{}, err
	}
	defer archive.Close()
	f, err := archive.Open(sourceFile)
	if err != nil {
		return Summary{}, err
	}
	defer f.Close()
	return Load(ctx, pool, f, minAddresses)
}

type streetID struct{ place, street string }

// Load replaces the register in one transaction, so searches keep seeing the
// old one until the new one is complete. It refuses a source with fewer than
// minAddresses addresses.
func Load(ctx context.Context, pool *pgxpool.Pool, source io.Reader, minAddresses int) (Summary, error) {
	streets, sum, err := read(source)
	if err != nil {
		return sum, err
	}
	if sum.Addresses == 0 || sum.Addresses < minAddresses {
		return sum, fmt.Errorf("source holds %d addresses, expected at least %d", sum.Addresses, max(1, minAddresses))
	}
	return sum, pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('address_register'))`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM address_register_streets`); err != nil {
			return err
		}
		ids := make([]streetID, 0, len(streets))
		for id := range streets {
			ids = append(ids, id)
		}
		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"address_register_streets"}, []string{"place_key", "street_key", "houses"},
			pgx.CopyFromSlice(len(ids), func(i int) ([]any, error) {
				return []any{ids[i].place, ids[i].street, string(streets[ids[i]])}, nil
			})); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO address_register_state (loaded_at, data_date, addresses) VALUES (now(), $1, $2)
			ON CONFLICT (singleton) DO UPDATE SET loaded_at=EXCLUDED.loaded_at, data_date=EXCLUDED.data_date, addresses=EXCLUDED.addresses`,
			sum.DataDate, sum.Addresses)
		return err
	})
}

func read(source io.Reader) (map[streetID][]byte, Summary, error) {
	streets := map[streetID][]byte{}
	places := map[string]string{}
	var sum Summary
	lines := bufio.NewScanner(source)
	for n := 1; lines.Scan(); n++ {
		line := strings.TrimSpace(lines.Text())
		if line == "" {
			continue
		}
		f := strings.Split(line, ";")
		if len(f) != fieldCount {
			return nil, sum, fmt.Errorf("line %d has %d fields, expected %d", n, len(f), fieldCount)
		}
		east, eastErr := strconv.ParseFloat(f[fieldEast], 64)
		north, northErr := strconv.ParseFloat(f[fieldNorth], 64)
		if eastErr != nil || northErr != nil {
			return nil, sum, fmt.Errorf("line %d has no coordinates", n)
		}
		place, ok := places[f[fieldPlace]]
		if !ok {
			place = placeKey(f[fieldPlace])
			places[f[fieldPlace]] = place
		}
		id := streetID{place, streetKey(f[fieldRoad])}
		house := houseKey(f[fieldHouse], f[fieldExtra])
		if id.place == "" || id.street == "" || strings.ContainsAny(house, ":;") {
			continue
		}
		p := fromUTM32(east, north)
		list := streets[id]
		if len(list) > 0 {
			list = append(list, ';')
		}
		list = append(append(list, house...), ':')
		list = append(strconv.AppendFloat(list, p.Lat, 'f', 6, 64), ',')
		streets[id] = strconv.AppendFloat(list, p.Lng, 'f', 6, 64)
		sum.Addresses++
		sum.DataDate = max(sum.DataDate, f[fieldDate])
	}
	sum.Streets = len(streets)
	return streets, sum, lines.Err()
}
