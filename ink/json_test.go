package ink

import "testing"

// A whole number written with a decimal point is a float, and prints as one.
func TestStoryNumbersKeepTheirType(t *testing.T) {
	tests := []struct {
		name string
		json string
		want string
	}{
		{"int stays int", `{"inkVersion":21,"root":[["ev",3,4,"+","/ev","out","done",null]]}`, "7"},
		{"whole float stays float", `{"inkVersion":21,"root":[["ev",3,4.0,"+","/ev","out","done",null]]}`, "7.0"},
		{"float", `{"inkVersion":21,"root":[["ev",2.5,"/ev","out","done",null]]}`, "2.5"},
		{"32 bit float arithmetic", `{"inkVersion":21,"root":[["ev",6,0.4,"*",2,"+","/ev","out","done",null]]}`, "4.4"},
		{"exponent is a float", `{"inkVersion":21,"root":[["ev",1e2,"/ev","out","done",null]]}`, "100.0"},
		{"int division truncates", `{"inkVersion":21,"root":[["ev",7,2,"/","/ev","out","done",null]]}`, "3"},
		{"comparison is a bool", `{"inkVersion":21,"root":[["ev",1,2,"<","/ev","out","done",null]]}`, "true"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			story, err := NewStory(tt.json)
			if err != nil {
				t.Fatalf("NewStory: %v", err)
			}
			got, err := story.Continue()
			if err != nil {
				t.Fatalf("Continue: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStoryVersionIsChecked(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		wantErr bool
	}{
		{"current", `{"inkVersion":21,"root":[["done",null]]}`, false},
		{"oldest supported", `{"inkVersion":18,"root":[["done",null]]}`, false},
		{"missing", `{"root":[["done",null]]}`, true},
		{"too old", `{"inkVersion":17,"root":[["done",null]]}`, true},
		{"too new", `{"inkVersion":22,"root":[["done",null]]}`, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewStory(tt.json)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewStory error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// An error in the story content is reported instead of being swallowed.
func TestStoryContentErrorIsReported(t *testing.T) {
	// "a" - "b": subtraction isn't defined for strings.
	story, err := NewStory(`{"inkVersion":21,"root":[["ev","str","^a","/str","str","^b","/str","-","/ev","out","done",null]]}`)
	if err != nil {
		t.Fatalf("NewStory: %v", err)
	}

	if _, err = story.Continue(); err == nil {
		t.Fatal("Continue: expected an error, got nil")
	}
	if !story.HasError() || len(story.GetCurrentErrors()) != 1 {
		t.Fatalf("expected one recorded error, got %v", story.GetCurrentErrors())
	}
	if story.CanContinue() {
		t.Error("the story should have ended after the error")
	}

	story.ResetErrors()
	if story.HasError() {
		t.Error("ResetErrors should clear the recorded errors")
	}
}
