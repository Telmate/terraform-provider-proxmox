package template

import "testing"

// A container can be created with an SSH public key instead of a password,
// so the template block must not force the password field to be set.
func TestSchemaDoesNotRequirePassword(t *testing.T) {
	if required := Schema().RequiredWith; len(required) != 0 {
		t.Fatalf("template must not require other fields, got RequiredWith %v", required)
	}
}
