package model

import (
	"testing"
)

func TestUserValidation(t *testing.T) {
	tests := []struct {
		name    string
		user    User
		wantErr bool
	}{
		{
			name: "正しい入力値(Name1文字, Age20)でのテスト",
			user: User{
				Name: "A",
				Age:  20,
			},
			wantErr: false,
		},
		{
			name: "正しい入力値(Name50文字, Age80)でのテスト",
			user: User{
				Name: "ああああああああああああああああああああああああああああああああああああああああああああああああああ",
				Age:  80,
			},
			wantErr: false,
		},
		{
			name: "Nameが空文字でのテスト",
			user: User{
				Name: "",
				Age:  30,
			},
			wantErr: true,
		},
		{
			name: "Nameが上限超過(51文字)でのテスト",
			user: User{
				Name: "あああああああああああああああああああああああああああああああああああああああああああああああああああ",
				Age:  30,
			},
			wantErr: true,
		},
		{
			name: "Ageが下限未満(19歳)でのテスト",
			user: User{
				Name: "Alice",
				Age:  19,
			},
			wantErr: true,
		},
		{
			name: "Ageが上限超過(81歳)でのテスト",
			user: User{
				Name: "Alice",
				Age:  81,
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.user.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("User.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
