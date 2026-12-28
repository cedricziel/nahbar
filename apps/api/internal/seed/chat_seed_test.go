package seed

import (
	"context"
	"os"
	"testing"

	"matthias/api/internal/db"
)

// Seeding twice leaves each demo tenant with its rooms once, and the room of
// selected people has members.
func TestDemoTenantsHaveChatRooms(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	for range 2 {
		if _, err := Run(ctx, pool); err != nil {
			t.Fatal(err)
		}
	}
	var rooms, members int
	if err := pool.QueryRow(ctx, `
		SELECT count(*), (SELECT count(*) FROM chat_room_members m JOIN chat_rooms r ON r.id = m.room_id
			WHERE r.tenant_id = t.id AND r.name = 'Frühdienst')
		FROM chat_rooms c JOIN tenants t ON t.id = c.tenant_id
		WHERE t.slug = $1 AND c.name IN ('Allgemein', 'Frühdienst', 'Leitung', 'Pausenraum')
		GROUP BY t.id`, specs[0].Slug).Scan(&rooms, &members); err != nil {
		t.Fatal(err)
	}
	if rooms != 4 || members == 0 {
		t.Errorf("%d rooms and %d people in Frühdienst, want 4 rooms and some people", rooms, members)
	}
}
