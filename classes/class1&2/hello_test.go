package hello

import "testing"

func TestSay(t *testing.T) {
	subtests := []struct {
		items  []string
		result string
	}{
		{
			result: "Hello, World!",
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
	for _, st := range subtests {
		if s := Say(st.items); s != st.result {
			t.Errorf("got %s, gave %v, wanted %s", s, st.items, st.result)
		}
	}
}
