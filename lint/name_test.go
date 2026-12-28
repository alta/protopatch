package lint

import "testing"

func TestNamePluralID(t *testing.T) {
	for input, want := range map[string]string{
		"ExampleIds":  "ExampleIDs",
		"Example_ids": "ExampleIDs",
		"IdsByName":   "IDsByName",
		"exampleIDs":  "exampleIDs",
		"idsByName":   "idsByName",
		"ExampleId":   "ExampleID",
		"ExampleKids": "ExampleKids",
	} {
		if got := Name(input, nil); got != want {
			t.Errorf("Name(%q) = %q, want %q", input, got, want)
		}
	}
	if got := Name("ExampleIds", map[string]bool{"IDS": true}); got != "ExampleIDS" {
		t.Errorf("explicit IDS initialism: got %q, want ExampleIDS", got)
	}
}
