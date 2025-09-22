package clock_test

import (
	"testing"
	"time"

	"github.com/fabiobluz/repo/rate-limiter-adv/internal/clock"
)

func TestSystemClock(t *testing.T) {
	clk := clock.System()
	
	// Verificar se o tempo retornado é próximo ao tempo atual
	now := time.Now()
	clockNow := clk.Now()
	
	diff := now.Sub(clockNow)
	if diff < -time.Second || diff > time.Second {
		t.Fatalf("clock time differs too much from system time: %v", diff)
	}
}

// Implementação de um relógio fixo para testes
type fixedClock struct {
	time time.Time
}

func (f fixedClock) Now() time.Time {
	return f.time
}

func TestClockInterface(t *testing.T) {
	// Testar que podemos usar uma implementação personalizada da interface Clock
	fixedTime := time.Date(2025, 9, 20, 10, 30, 0, 0, time.UTC)
	fixed := fixedClock{time: fixedTime}
	
	// Verificar se o relógio fixo retorna o tempo esperado
	if fixed.Now() != fixedTime {
		t.Fatalf("fixed clock returned unexpected time: %v, expected: %v", fixed.Now(), fixedTime)
	}
	
	// Verificar que o relógio fixo satisfaz a interface Clock
	var _ clock.Clock = fixed
}
