package i18n

import (
	"reflect"
	"testing"
)

var cats = Catalogs{
	"en": {"hello": "Hello, %s", "bye": "Bye"},
	"hu": {"hello": "Szia, %s"},
}

func TestTranslator(t *testing.T) {
	hu := New(cats, Detect("hu_HU.UTF-8"))
	if hu.Lang() != "hu" || hu.T("hello", "Ada") != "Szia, Ada" || hu.T("bye") != "Bye" || hu.T("nope") != "nope" {
		t.Errorf("hu: %q %q %q", hu.T("hello", "Ada"), hu.T("bye"), hu.T("nope"))
	}
	if de := New(cats, "de"); de.Lang() != Base || de.T("hello", "Ada") != "Hello, Ada" {
		t.Error("an unknown language is not English")
	}
	if Detect("C") != Base || Detect("") != Base {
		t.Error("Detect")
	}
	if (Translator{}).T("x") != "x" {
		t.Error("zero value")
	}
}

func TestMissing(t *testing.T) {
	if got := Missing(cats); !reflect.DeepEqual(got, []string{"hu: bye"}) {
		t.Errorf("Missing = %v", got)
	}
}
