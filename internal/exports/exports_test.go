package exports_test

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/apptest"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/exports"
)

// A spreadsheet of the audit log is asked for, made by a job, and handed over
// while its link works; only to the admin who asked.
func TestAnAuditSpreadsheetIsMadeInTheBackground(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	a.User("ada@example.com", domain.RoleAdmin)
	a.User("bola@example.com", domain.RoleAdmin)
	_, ada := a.SignIn("ada@example.com")
	_, bola := a.SignIn("bola@example.com")

	x, err := a.Exports.Ask(ctx, ada, exports.Request{
		Kind:    "audit-log",
		Filters: exports.Filters{"search": "sign"},
	})
	if err != nil || x.Status != "queued" {
		t.Fatalf("asked: %+v, %v", x, err)
	}
	if _, _, err := a.Exports.Open(ctx, ada, x.ID); err == nil {
		t.Error("opened before it was made")
	}
	if ran, err := a.Jobs.RunOnce(ctx); !ran || err != nil {
		t.Fatalf("the job: %v %v", ran, err)
	}
	mine, _ := a.Exports.Mine(ctx, ada, "audit-log")
	if len(mine) != 1 ||
		mine[0].Status != "succeeded" ||
		!mine[0].Ready ||
		mine[0].Rows == 0 ||
		!strings.HasSuffix(mine[0].FileName, ".xlsx") {
		t.Fatalf("made: %+v", mine)
	}
	if others, _ := a.Exports.Mine(ctx, bola, "audit-log"); len(others) != 0 {
		t.Errorf("another admin sees it: %+v", others)
	}
	if _, _, err := a.Exports.Open(ctx, bola, x.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("another admin opened it: %v", err)
	}

	body, _, err := a.Exports.Open(ctx, ada, x.ID)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(body)
	_ = body.Close()
	sheet := sheetOf(t, data)
	if !strings.Contains(sheet, "When") || strings.Count(sheet, "<row ") != mine[0].Rows+1 {
		t.Errorf(
			"the sheet has %d rows for %d: %.200s",
			strings.Count(sheet, "<row "),
			mine[0].Rows,
			sheet,
		)
	}

	// The link stops working, and the nightly clean removes it.
	a.SQL(`UPDATE exports SET expires_at = now() - interval '1 minute'`)
	if _, _, err := a.Exports.Open(ctx, ada, x.ID); err == nil {
		t.Error("opened after the link expired")
	}
	if n, err := a.Exports.Clean(ctx, domain.Job("test")); n != 1 || err != nil {
		t.Errorf("cleaned %d: %v", n, err)
	}

	// Anyone who is not an admin cannot ask.
	a.User("musa@example.com", domain.RoleAgent)
	_, musa := a.SignIn("musa@example.com")
	if _, err := a.Exports.Ask(ctx, musa, exports.Request{Kind: "audit-log"}); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("a non-admin asked: %v", err)
	}
}

// A list is exported as its page filters it, by someone who may see it.
func TestAListIsExportedAsItIsFiltered(t *testing.T) {
	a, ctx := apptest.New(t), t.Context()
	a.User("ada@example.com", domain.RoleAdmin)
	a.User("bola@example.com", domain.RoleMember)
	_, ada := a.SignIn("ada@example.com")
	_, bola := a.SignIn("bola@example.com")

	// Every list can be made, also an empty one.
	for _, kind := range []string{"users", "tickets"} {
		if _, err := a.Exports.Ask(ctx, ada, exports.Request{Kind: kind}); err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		if ran, err := a.Jobs.RunOnce(ctx); !ran || err != nil {
			t.Fatalf("%s: the job: %v %v", kind, ran, err)
		}
		if mine, _ := a.Exports.Mine(ctx, ada, kind); len(mine) != 1 || !mine[0].Ready {
			t.Errorf("%s: %+v", kind, mine)
		}
	}

	x, err := a.Exports.Ask(ctx, ada, exports.Request{
		Kind:    "users",
		Filters: exports.Filters{"search": "bola"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Jobs.RunOnce(ctx); err != nil {
		t.Fatal(err)
	}
	body, _, err := a.Exports.Open(ctx, ada, x.ID)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(body)
	_ = body.Close()
	sheet := sheetOf(t, data)
	if !strings.Contains(sheet, "bola@example.com") || strings.Contains(sheet, "ada@example.com") {
		t.Errorf("the search did not narrow it: %s", sheet)
	}

	// Only an admin lists users, so only an admin exports them.
	if _, err := a.Exports.Ask(ctx, bola, exports.Request{Kind: "users"}); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("a member exported the users: %v", err)
	}
	if _, err := a.Exports.Ask(ctx, bola, exports.Request{Kind: "nothing"}); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("an unknown list: %v", err)
	}
}

// sheetOf is the XML of a spreadsheet's one sheet.
func sheetOf(t *testing.T, data []byte) string {
	t.Helper()
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("not a spreadsheet: %v", err)
	}
	f, err := z.Open("xl/worksheets/sheet1.xml")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	b, _ := io.ReadAll(f)
	return string(b)
}
