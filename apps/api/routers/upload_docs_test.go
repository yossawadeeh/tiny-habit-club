package routers

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"tiny-habit-club/api/shared/utils"
)

// The `description:"..."` tags are literals, so a test keeps them in step with
// the one limit (task 071, [C #71]).
func TestUploadDocsStateTheSharedLimit(t *testing.T) {
	want := fmt.Sprintf("up to %d MB", utils.MaxImageMB)
	if want != "up to 10 MB" {
		t.Fatalf("limit text = %q, want 10 MB", want)
	}
	for name, typ := range map[string]reflect.Type{
		"avatarUpload": reflect.TypeOf(avatarUpload{}),
		"fileUpload":   reflect.TypeOf(fileUpload{}),
	} {
		f, ok := typ.FieldByName("File")
		if !ok {
			t.Fatalf("%s has no File field", name)
		}
		if d := f.Tag.Get("description"); !strings.Contains(d, want) {
			t.Errorf("%s.File description = %q, want it to contain %q", name, d, want)
		}
	}
}
