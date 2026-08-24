package verifycase

import (
	"context"
	"testing"

	"elevator/internal/part"
)

func TestPartLifeCurrentUsage(t *testing.T) {
	svc := part.NewService(newPartMemoryStore(), usageFixed{value: 500})
	p, err := svc.Register(context.Background(), part.RegisterInput{ElevatorID: "e1", Name: "钢丝绳", MaxLife: 10000})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	life, err := svc.Life(context.Background(), p.ID)
	if err != nil {
		t.Fatalf("life: %v", err)
	}
	if life != 500 {
		t.Fatalf("life = %d, want live usage 500", life)
	}
}
