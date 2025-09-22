package store

import (
	"context"
	"testing"
	"time"
)

func TestMemStoreIncrAndGetWindow(t *testing.T) {
	store := NewMemStore()
	ctx := context.Background()
	key := "test-key"
	now := time.Now()
	
	// Primeira requisição
	count, err := store.IncrAndGetWindow(ctx, key, now, time.Second)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected count 1, got %d", count)
	}
	
	// Segunda requisição no mesmo segundo
	count, err = store.IncrAndGetWindow(ctx, key, now, time.Second)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected count 2, got %d", count)
	}
}

func TestMemStoreWindowSliding(t *testing.T) {
	store := NewMemStore()
	ctx := context.Background()
	key := "test-key"
	now := time.Now()
	
	// Adicionar contagens em diferentes segundos dentro da janela
	for i := 0; i < 3; i++ {
		timestamp := now.Add(time.Duration(i) * time.Second)
		count, err := store.IncrAndGetWindow(ctx, key, timestamp, 5*time.Second)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if count != int64(i+1) {
			t.Fatalf("expected count %d, got %d", i+1, count)
		}
	}
	
	// Verificar que contagens antigas são descartadas
	futureTime := now.Add(6 * time.Second)
	
	// Limpar o estado anterior para garantir que o teste seja determinístico
	store = NewMemStore()
	
	count, err := store.IncrAndGetWindow(ctx, key, futureTime, 5*time.Second)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected count 1 (old counts discarded), got %d", count)
	}
}

func TestMemStoreBanTTL(t *testing.T) {
	store := NewMemStore()
	ctx := context.Background()
	banKey := "ban:test"
	
	// Inicialmente não deve haver ban
	ttl, err := store.GetBanTTL(ctx, banKey)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ttl != 0 {
		t.Fatalf("expected ttl 0 for non-existent ban, got %v", ttl)
	}
	
	// Definir um ban
	err = store.SetBan(ctx, banKey, 100*time.Millisecond)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	// Verificar que o ban existe
	ttl, err = store.GetBanTTL(ctx, banKey)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ttl <= 0 {
		t.Fatalf("expected positive ttl, got %v", ttl)
	}
	
	// Esperar o ban expirar
	time.Sleep(150 * time.Millisecond)
	
	// Verificar que o ban foi removido
	ttl, err = store.GetBanTTL(ctx, banKey)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ttl != 0 {
		t.Fatalf("expected ttl 0 for expired ban, got %v", ttl)
	}
}

func TestMemStoreMultipleKeys(t *testing.T) {
	store := NewMemStore()
	ctx := context.Background()
	now := time.Now()
	
	// Incrementar contadores para diferentes chaves
	keys := []string{"key1", "key2", "key3"}
	for i, key := range keys {
		for j := 0; j < i+1; j++ {
			count, err := store.IncrAndGetWindow(ctx, key, now, time.Second)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if count != int64(j+1) {
				t.Fatalf("expected count %d for key %s, got %d", j+1, key, count)
			}
		}
	}
	
	// Verificar que os contadores são independentes
	for i, key := range keys {
		count, err := store.IncrAndGetWindow(ctx, key, now, time.Second)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if count != int64(i+2) { // i+1 incrementos anteriores + 1 agora
			t.Fatalf("expected count %d for key %s, got %d", i+2, key, count)
		}
	}
}

func TestMemStoreClose(t *testing.T) {
	store := NewMemStore()
	err := store.Close()
	if err != nil {
		t.Fatalf("unexpected error on close: %v", err)
	}
}

func TestMemStoreConcurrentAccess(t *testing.T) {
	store := NewMemStore()
	ctx := context.Background()
	key := "test-key"
	now := time.Now()
	
	// Executar incrementos concorrentes
	const numGoroutines = 10
	const incrementsPerGoroutine = 100
	
	done := make(chan struct{})
	
	for i := 0; i < numGoroutines; i++ {
		go func() {
			for j := 0; j < incrementsPerGoroutine; j++ {
				_, err := store.IncrAndGetWindow(ctx, key, now, time.Second)
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
			done <- struct{}{}
		}()
	}
	
	// Aguardar todas as goroutines terminarem
	for i := 0; i < numGoroutines; i++ {
		<-done
	}
	
	// Verificar o contador final
	count, err := store.IncrAndGetWindow(ctx, key, now, time.Second)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	expectedCount := int64(numGoroutines*incrementsPerGoroutine + 1) // +1 para o incremento final
	if count != expectedCount {
		t.Fatalf("expected count %d, got %d", expectedCount, count)
	}
}
