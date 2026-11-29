package parser

import (
	"reflect"
	"testing"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    []int
		wantErr bool
	}{
		{"une seule chaîne", []string{"2 1 3 6 5 8"}, []int{2, 1, 3, 6, 5, 8}, false},
		{"plusieurs arguments", []string{"3", "2", "1"}, []int{3, 2, 1}, false},
		{"mélange", []string{"3 2", "1"}, []int{3, 2, 1}, false},
		{"négatifs", []string{"-5 0 7"}, []int{-5, 0, 7}, false},
		{"espaces en trop", []string{"  4   2 "}, []int{4, 2}, false},
		{"pas un entier", []string{"0 one 2 3"}, nil, true},
		{"nombre décimal", []string{"1 2.5"}, nil, true},
		{"doublon", []string{"48213 48209 48215 48209 48212"}, nil, true},
		{"doublon avec signe +", []string{"5 +5"}, nil, true},
		{"argument vide", []string{""}, nil, true},
		{"dépassement", []string{"99999999999999999999"}, nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseArgs(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("erreur = %v, attendu erreur = %v", err, tt.wantErr)
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("obtenu %v, attendu %v", got, tt.want)
			}
		})
	}
}
