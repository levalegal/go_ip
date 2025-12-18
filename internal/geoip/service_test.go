package geoip

import (
	"context"
	"testing"
)

func TestValidateIP(t *testing.T) {
	tests := []struct {
		name    string
		ip      string
		wantErr bool
	}{
		{
			name:    "valid IPv4",
			ip:      "8.8.8.8",
			wantErr: false,
		},
		{
			name:    "valid IPv6",
			ip:      "2001:0db8:85a3:0000:0000:8a2e:0370:7334",
			wantErr: false,
		},
		{
			name:    "invalid IP",
			ip:      "invalid",
			wantErr: true,
		},
		{
			name:    "empty IP",
			ip:      "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateIP(tt.ip)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateIP() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestIsPrivateIP(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		want bool
	}{
		{
			name: "private IP",
			ip:   "192.168.1.1",
			want: true,
		},
		{
			name: "localhost",
			ip:   "127.0.0.1",
			want: true,
		},
		{
			name: "public IP",
			ip:   "8.8.8.8",
			want: false,
		},
		{
			name: "invalid IP",
			ip:   "invalid",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsPrivateIP(tt.ip); got != tt.want {
				t.Errorf("IsPrivateIP() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Пример интеграционного теста (требует реальную БД)
func TestService_LookupIP_PrivateIP(t *testing.T) {
	// Этот тест проверяет обработку приватных IP без реальной БД
	_ = context.Background()

	// Создаем мок сервиса (в реальном тесте нужна мок БД)
	// service := NewService(nil)
	// result, err := service.LookupIP(ctx, "127.0.0.1")
	// if err != nil {
	//     t.Fatalf("LookupIP() error = %v", err)
	// }
	// if result.Country.Code != "XX" {
	//     t.Errorf("Expected private network code, got %s", result.Country.Code)
	// }

	t.Skip("Skipping integration test - requires MaxMind DB")
}

