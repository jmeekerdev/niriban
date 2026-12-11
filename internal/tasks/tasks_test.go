package tasks

import (
	"errors"
	"slices"
	"testing"
	"time"
)

type fake struct {
	name     string
	items    []Item
	err      error
	finished []string
	finishes bool
	calls    int
}

func (f *fake) Name() string             { return f.name }
func (f *fake) Mine() ([]Item, error)    { f.calls++; return f.items, f.err }
func (f *fake) Browse(key string) string { return "https://" + f.name + "/" + key }
func (f *fake) Finishes() bool           { return f.finishes }
func (f *fake) Owns(key string) bool {
	return slices.ContainsFunc(f.items, func(i Item) bool { return i.Key == key })
}
func (f *fake) Finish(key string) (string, error) {
	f.finished = append(f.finished, key)
	return "Done", nil
}

func TestSourcesMergeAndReportEachSourcesError(t *testing.T) {
	a := &fake{name: "a", items: []Item{{Key: "A-1"}}, finishes: true}
	b := &fake{name: "b", items: []Item{{Key: "#b"}}, err: errors.New("down")}
	items, status := Sources{a, b}.Mine()
	if !slices.Equal(keys(items), []string{"A-1", "#b"}) {
		t.Fatalf("items %v", keys(items))
	}
	if len(status) != 2 || status[0] != (Status{Name: "a", Finish: true}) || status[1].Error != "down" {
		t.Fatalf("status %+v", status)
	}
	if items[0].Source != "a" || items[0].URL != "https://a/A-1" {
		t.Fatalf("item %+v", items[0])
	}
}

func TestSourcesRouteFinishToTheOwner(t *testing.T) {
	a := &fake{name: "a", items: []Item{{Key: "A-1"}}, finishes: true}
	b := &fake{name: "b", items: []Item{{Key: "#b"}}, finishes: true}
	src, status, err := Sources{a, b}.Finish("#b")
	if src != "b" || status != "Done" || err != nil || len(b.finished) != 1 || len(a.finished) != 0 {
		t.Fatalf("%q %q %v", src, status, err)
	}
}

func TestSourcesSkipFinishWhenTheOwnerDoesNotFinish(t *testing.T) {
	a := &fake{name: "a", items: []Item{{Key: "A-1"}}}
	if src, _, _ := (Sources{a}).Finish("A-1"); src != "" || len(a.finished) != 0 {
		t.Fatalf("finished by %q", src)
	}
	if src, _, _ := (Sources{a}).Finish("Z-9"); src != "" {
		t.Fatalf("unowned finished by %q", src)
	}
}

func TestSourceOfAndBrowse(t *testing.T) {
	s := Sources{&fake{name: "a", items: []Item{{Key: "A-1"}}}}
	if s.SourceOf("A-1") != "a" || s.Browse("A-1") != "https://a/A-1" || s.Browse("Z-1") != "" || s.SourceOf("Z-1") != "" {
		t.Fatal("lookup")
	}
}

func TestCachedFetchesOncePerTTLAndKeepsTheLastListOnError(t *testing.T) {
	now := day
	f := &fake{name: "a", items: []Item{{Key: "A-1"}, {Key: "A-2"}}, finishes: true}
	c := Cache(f, 2*time.Minute, func() time.Time { return now })
	c.Mine()
	c.Mine()
	if f.calls != 1 {
		t.Fatalf("calls %d", f.calls)
	}
	now = now.Add(3 * time.Minute)
	f.err = errors.New("401")
	items, err := c.Mine()
	if f.calls != 2 || err == nil || len(items) != 2 {
		t.Fatalf("calls %d err %v items %v", f.calls, err, items)
	}
	c.Refresh()
	c.Mine()
	if f.calls != 3 {
		t.Fatalf("refresh ignored: %d", f.calls)
	}
}

func TestCachedDropsAFinishedItem(t *testing.T) {
	f := &fake{name: "a", items: []Item{{Key: "A-1"}, {Key: "A-2"}}, finishes: true}
	c := Cache(f, time.Hour, time.Now)
	c.Mine()
	c.Finish("A-1")
	if items, _ := c.Mine(); !slices.Equal(keys(items), []string{"A-2"}) || !c.Owns("A-1") {
		t.Fatalf("items %v", keys(items))
	}
}
