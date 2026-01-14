package main

import (
	"log"
	"strings"
	"testing"
)

func TestWordCount(t *testing.T) {

	tests := []struct {
		name    string
		content string
		want    int
	}{

		{
			name:    "check the words count is five or not",
			content: "one two three four five",
			want:    5,
		},

		{
			name:    "check the empty file's word count is Zero or not",
			content: "",
			want:    0,
		},
		{
			name:    "check two space",
			content: "My name is Tanvir  Rifat",
			want:    5,
		},
	}

	for _, v := range tests {

		t.Run(v.name, func(t *testing.T) {

			res := countWords(strings.NewReader(v.content))

			if res != v.want {

				t.Logf("Error : got %d and want %d\n", res, v.want)
				t.Fail()
			} else {

				log.Println("Success")
			}

		})
	}

}
