package pagination

import (
	"encoding/json"
	"errors"
	"net/url"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		query   string
		want    Params
		wantErr error
	}{
		{"", Params{Limit: 20}, nil},
		{"limit=5&offset=10", Params{Limit: 5, Offset: 10}, nil},
		{"limit=100", Params{Limit: 100}, nil},
		{"limit=0", Params{}, ErrInvalidLimit},
		{"limit=101", Params{}, ErrInvalidLimit},
		{"limit=abc", Params{}, ErrInvalidLimit},
		{"offset=-1", Params{}, ErrInvalidOffset},
		{"offset=99999999999999999999", Params{}, ErrInvalidOffset},
	}

	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			query, err := url.ParseQuery(tt.query)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Parse(query)
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Errorf("Parse() = %+v, %v; want %+v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestNewPageEncodesNilItemsAsEmptyArray(t *testing.T) {
	got, err := json.Marshal(NewPage[int](nil, 0, Params{Limit: 20}))
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"items":[],"total":0,"limit":20,"offset":0}`; string(got) != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
