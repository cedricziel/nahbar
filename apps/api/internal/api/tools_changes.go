package api

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
)

// changeTools mirror the change log and history endpoints for MCP clients.
func changeTools() []Tool {
	str := func(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
	num := func(desc string) map[string]any { return map[string]any{"type": "number", "description": desc} }
	object := func(props map[string]any, required ...string) map[string]any {
		schema := map[string]any{"type": "object", "properties": props}
		if len(required) > 0 {
			schema["required"] = required
		}
		return schema
	}
	return []Tool{
		{
			Name: "list_changes",
			Description: "Zeigt das Änderungsprotokoll: fachliche Vorgänge mit den Datenänderungen derselben Transaktion " +
				"und Datenänderungen ohne Vorgang, neueste zuerst. Mit nextCursor als cursor geht es weiter.",
			Permission: "aenderungen.lesen",
			Title:      "Änderungsprotokoll anzeigen",
			InputSchema: object(map[string]any{
				"from":        str("Ab Datum YYYY-MM-DD"),
				"to":          str("Bis Datum YYYY-MM-DD (einschließlich)"),
				"entity":      str("Entität, z. B. client, visit, invoice"),
				"entityId":    str("ID eines Datensatzes"),
				"actorUserId": str("ID des Benutzers, der geändert hat"),
				"op":          str("create, update oder delete"),
				"channel":     str("app, api, mcp, assistant, system oder public"),
				"limit":       num("Einträge je Seite, 1 bis 200, Standard 50"),
				"cursor":      str("nextCursor der vorigen Seite"),
			}),
			Run: runListChanges,
		},
		{
			Name: "list_access",
			Description: "Zeigt das Zugriffsprotokoll: wer wann welche Route oder welches Werkzeug mit welchen IDs aufgerufen hat und " +
				"mit welchem Ergebnis, neueste zuerst. Ohne Suchbegriffe, Inhalte und Namen in den Einträgen. Mit nextCursor als cursor geht es weiter.",
			Permission: "aenderungen.lesen",
			Title:      "Zugriffsprotokoll anzeigen",
			InputSchema: object(map[string]any{
				"from":     str("Ab Datum YYYY-MM-DD"),
				"to":       str("Bis Datum YYYY-MM-DD (einschließlich)"),
				"userId":   str("ID des Benutzers, der zugegriffen hat"),
				"entityId": str("ID eines Datensatzes, der angesprochen wurde"),
				"route":    str("Route wie /api/v1/clients/{id}"),
				"status":   num("HTTP-Status, z. B. 403"),
				"limit":    num("Einträge je Seite, 1 bis 200, Standard 50"),
				"cursor":   str("nextCursor der vorigen Seite"),
			}),
			Run: runListAccess,
		},
		{
			Name:        "entity_history",
			Description: "Listet die Versionen eines Datensatzes mit Person, Zeitpunkt, Kanal und geänderten Feldern, neueste zuerst, und in viewedBy, wer ihn eingesehen hat.",
			Permission:  "aenderungen.lesen",
			Title:       "Verlauf eines Datensatzes anzeigen",
			InputSchema: object(map[string]any{
				"entity":   str("Entität, z. B. client, employee, assignment, visit, invoice, payer, service_type"),
				"entityId": str("ID des Datensatzes"),
			}, "entity", "entityId"),
			Run: runEntityHistory,
		},
		{
			Name: "entity_version",
			Description: "Zeigt den Zustand eines Datensatzes in einer Version. Mit compare werden stattdessen " +
				"die Felder aufgelistet, die sich zwischen den beiden Versionen unterscheiden.",
			Permission: "aenderungen.lesen",
			Title:      "Version eines Datensatzes anzeigen",
			InputSchema: object(map[string]any{
				"entity":   str("Entität, z. B. client"),
				"entityId": str("ID des Datensatzes"),
				"version":  num("Versionsnummer"),
				"compare":  num("Zweite Versionsnummer für den Vergleich"),
			}, "entity", "entityId", "version"),
			Run: runEntityVersion,
		},
	}
}

func changeReaderOf(tc *ToolContext) changeReader {
	return changeReader{ctx: tc.Ctx, q: tc.Q, tenantID: tc.TenantID, chatUser: chatReaderID(tc.Claims)}
}

// argText reads an argument that may arrive as text or as a number.
func argText(args map[string]any, key string) string {
	if v, ok := args[key].(float64); ok {
		return strconv.Itoa(int(v))
	}
	return argString(args, key)
}

func runListChanges(tc *ToolContext, args map[string]any) (any, error) {
	f, problem := parseChangeFilter(func(key string) string { return argText(args, key) })
	if problem != "" {
		return nil, errors.New(problem)
	}
	items, next, err := changeReaderOf(tc).feed(f)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": items, "nextCursor": next}, nil
}

// historyArgs validates the entity and record ID every history tool takes.
func historyArgs(args map[string]any) (entity, id string, err error) {
	entity, id = argString(args, "entity"), argString(args, "entityId")
	if !entityNamePattern.MatchString(entity) || !uuidPattern.MatchString(id) {
		return "", "", errors.New("entity must be a name like client and entityId a UUID")
	}
	return entity, id, nil
}

func historyError(err error, notFound string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return errors.New(notFound)
	}
	return err
}

func runEntityHistory(tc *ToolContext, args map[string]any) (any, error) {
	entity, id, err := historyArgs(args)
	if err != nil {
		return nil, err
	}
	out, err := changeReaderOf(tc).history(entity, id)
	return out, historyError(err, "no history for this record")
}

func runEntityVersion(tc *ToolContext, args map[string]any) (any, error) {
	entity, id, err := historyArgs(args)
	if err != nil {
		return nil, err
	}
	version := argInt(args, "version")
	if version < 1 {
		return nil, errors.New("version must be a positive number")
	}
	reader := changeReaderOf(tc)
	if _, ok := args["compare"]; ok {
		other := argInt(args, "compare")
		if other < 1 {
			return nil, fmt.Errorf("compare must be a positive version number")
		}
		out, err := reader.compare(entity, id, version, other)
		return out, historyError(err, "version not found")
	}
	out, err := reader.version(entity, id, version)
	return out, historyError(err, "version not found")
}
