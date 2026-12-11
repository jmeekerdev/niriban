package tasks

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

var day = time.Date(2027, 1, 4, 9, 0, 0, 0, time.Local)

func write(t *testing.T, name, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(body), 0o640); err != nil {
		t.Fatal(err)
	}
	return p
}

func keys(items []Item) []string {
	var out []string
	for _, i := range items {
		out = append(out, i.Key)
	}
	return out
}

func TestSlugIsReadableShortAndNeverLooksLikeATicket(t *testing.T) {
	cases := map[string]string{
		"Fix the gutter":           "#fix-the-gutter",
		"  Call Mum re: Sunday!! ": "#call-mum-re-sunday",
		"OPS-12":                   "#ops-12",
		"Write a very long description of the plan": "#write-a-very-long-description",
		"🎉": "#item",
	}
	for in, want := range cases {
		if got := slug(in); got != want {
			t.Errorf("slug(%q) = %q, want %q", in, got, want)
		}
		if !IsLocal(slug(in)) {
			t.Errorf("%q is not local", slug(in))
		}
	}
}

func TestMarkdownListsOpenItemsUnderTheirHeading(t *testing.T) {
	p := write(t, "todo.md", "# Home\n- [ ] Fix the gutter\n- [x] Buy paint\n\n## Garden\n  * [ ] Prune roses\nplain line\n- [ ] Fix the gutter\n")
	items, err := NewFile(p, true, nil).Mine()
	if err != nil {
		t.Fatal(err)
	}
	if got := keys(items); !slices.Equal(got, []string{"#fix-the-gutter", "#prune-roses", "#fix-the-gutter-2"}) {
		t.Fatalf("keys %v", got)
	}
	if items[0].Summary != "Fix the gutter" || items[0].Status != "Home" || items[1].Status != "Garden" || items[0].Source != "todo.md" {
		t.Fatalf("items %+v", items)
	}
}

func TestTodoTxtListsOpenItemsWithPriority(t *testing.T) {
	p := write(t, "todo.txt", "(A) 2027-01-01 Call the plumber +house @phone\nx 2027-01-02 Old thing\n\n2027-01-03 Read a book\n")
	items, err := NewFile(p, true, nil).Mine()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].Summary != "Call the plumber +house @phone" || items[0].Status != "(A)" ||
		items[0].Key != "#call-the-plumber-house-phone" || items[1].Summary != "Read a book" || items[1].Status != "" {
		t.Fatalf("items %+v", items)
	}
}

func TestMarkdownFinishChecksOffOnlyThatItem(t *testing.T) {
	p := write(t, "todo.md", "- [ ] Fix the gutter\n- [ ] Prune roses\n- [ ] Fix the gutter\n")
	f := NewFile(p, true, func() time.Time { return day })
	if _, err := f.Finish("#fix-the-gutter-2"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	if string(b) != "- [ ] Fix the gutter\n- [ ] Prune roses\n- [x] Fix the gutter\n" {
		t.Fatalf("file %q", b)
	}
	if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o640 {
		t.Fatalf("mode %v", fi.Mode())
	}
}

func TestTodoTxtFinishMarksDoneWithDateAndKeepsPriority(t *testing.T) {
	p := write(t, "todo.txt", "(A) 2027-01-01 Call the plumber\nRead a book")
	f := NewFile(p, true, func() time.Time { return day })
	if _, err := f.Finish("#call-the-plumber"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	if string(b) != "x 2027-01-04 2027-01-01 Call the plumber pri:A\nRead a book" {
		t.Fatalf("file %q", b)
	}
}

func TestFinishFailsForAnItemNoLongerInTheFile(t *testing.T) {
	p := write(t, "todo.md", "- [ ] Prune roses\n")
	_, err := NewFile(p, true, nil).Finish("#fix-the-gutter")
	if err == nil || !strings.Contains(err.Error(), "no open item") {
		t.Fatalf("err %v", err)
	}
}

func TestFinishWritesThroughASymlink(t *testing.T) {
	real := write(t, "notes.md", "- [ ] Prune roses\n")
	link := filepath.Join(t.TempDir(), "todo.md")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	if _, err := NewFile(link, true, nil).Finish("#prune-roses"); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Lstat(link); fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("link replaced")
	}
	if b, _ := os.ReadFile(real); string(b) != "- [x] Prune roses\n" {
		t.Fatalf("file %q", b)
	}
}

func TestOwnsOnlyItsOpenItems(t *testing.T) {
	f := NewFile(write(t, "todo.md", "- [ ] Prune roses\n"), true, nil)
	if !f.Owns("#prune-roses") || f.Owns("#other") || f.Owns("OPS-1") {
		t.Fatal("owns")
	}
}

func TestMissingFileIsAnError(t *testing.T) {
	if _, err := NewFile(filepath.Join(t.TempDir(), "none.md"), true, nil).Mine(); err == nil {
		t.Fatal("no error")
	}
}
