package jira

import (
	"strings"
	"testing"
)

const transitions = "/rest/api/3/issue/OPS-12/transitions"

func TestFinishPrefersTheTransitionNamedDone(t *testing.T) {
	c, calls := fake(t, map[string]string{
		"GET " + transitions: `{"transitions":[
		  {"id":"11","name":"Start","to":{"name":"In Progress","statusCategory":{"key":"indeterminate"}}},
		  {"id":"31","name":"Won't do","to":{"name":"Closed","statusCategory":{"key":"done"}}},
		  {"id":"41","name":"Finish","to":{"name":"Done","statusCategory":{"key":"done"}}}]}`,
		"POST " + transitions: ``,
	})
	got, err := c.Finish("OPS-12")
	if err != nil || got != "Done" {
		t.Fatalf("got %q %v", got, err)
	}
	if post := (*calls)[1]; post.method != "POST" || post.body != `{"transition":{"id":"41"}}` {
		t.Fatalf("post %+v", post)
	}
}

func TestFinishTakesTheFirstDoneCategory(t *testing.T) {
	c, calls := fake(t, map[string]string{
		"GET " + transitions: `{"transitions":[
		  {"id":"11","name":"Start","to":{"name":"In Progress","statusCategory":{"key":"indeterminate"}}},
		  {"id":"51","name":"Resolve","to":{"name":"Resolved","statusCategory":{"key":"done"}}}]}`,
		"POST " + transitions: ``,
	})
	if got, err := c.Finish("OPS-12"); err != nil || got != "Resolved" || (*calls)[1].body != `{"transition":{"id":"51"}}` {
		t.Fatalf("got %q %v %+v", got, err, *calls)
	}
}

func TestFinishWithoutADoneTransitionFails(t *testing.T) {
	c, calls := fake(t, map[string]string{
		"GET " + transitions: `{"transitions":[{"id":"21","name":"Review","to":{"name":"In Review","statusCategory":{"key":"indeterminate"}}}]}`,
	})
	_, err := c.Finish("OPS-12")
	if err == nil || !strings.Contains(err.Error(), "no transition to Done") || !strings.Contains(err.Error(), "In Review") || len(*calls) != 1 {
		t.Fatalf("err %v calls %+v", err, *calls)
	}
}
