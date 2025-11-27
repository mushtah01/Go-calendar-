package main

import "testing"

func Add(a int, b int) int {
    return a + b
}
func TestAdd(t *testing.T) {
    result := Add(1, 2)
    if result != 3 {
        t.Errorf("Expected 3, got %d", result)
    }
}

func BenchmarkAdd(b *testing.B) { // передаем testing.B
    for i := 0; i < b.N; i++ { // b.N — достаточное количество итераций (выбирается компилятором)
        _ = Add(123, 456) // вызов тестируемой функции 
    }
}
