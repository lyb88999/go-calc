package calc

import (
	"testing"
)

func TestSum(t *testing.T) {
	// 测试整数
	intSlice := []int{1, 2, 3, 4, 5}
	if got := Sum(intSlice); got != 15 {
		t.Errorf("Sum() = %v, want %v", got, 15)
	}

	// 测试浮点数
	floatSlice := []float64{1.5, 2.5, 3.0}
	if got := Sum(floatSlice); got != 7.0 {
		t.Errorf("Sum() = %v, want %v", got, 7.0)
	}
}

func TestProduct(t *testing.T) {
	intSlice := []int{2, 3, 4}
	if got := Product(intSlice); got != 24 {
		t.Errorf("Product() = %v, want %v", got, 24)
	}
}

func TestAverage(t *testing.T) {
	intSlice := []int{1, 2, 3, 4, 5}
	if got := Average(intSlice); got != 3.0 {
		t.Errorf("Average() = %v, want %v", got, 3.0)
	}
}
