package hello

import "testing"

func TestSay(t *testing.T) {
	subsets := []struct {
		items  []string
		result string
	}{
		{
			result: "Hello, world!",
		},
		{
			items:  []string{"Muslim"},
			result: "Hello, Muslim!",
		},
		{
			items:  []string{"Matt", "Cary", "Anne"},
			result: "Hello, Matt, Cary, Anne!",
		},
	}

	for _, st := range subsets {
		if s := Say(st.items); s != st.result {
			t.Errorf("Got %s, gave %v, wanted %s", s, st.items, st.result)
		}
	}
}
