package calc

import (
	"golang.org/x/exp/constraints"
	"math"
)

// Number 定义数字类型约束（不包含Complex）
type Number interface {
	constraints.Integer | constraints.Float
}

// ComplexNumber 包含复数类型
type ComplexNumber interface {
	constraints.Integer | constraints.Float | constraints.Complex
}

// Sum 计算切片元素之和
func Sum[T ComplexNumber](slice []T) T {
	var result T
	for _, v := range slice {
		result += v
	}
	return result
}

// Product 计算切片元素乘积
func Product[T ComplexNumber](slice []T) T {
	if len(slice) == 0 {
		return 0
	}
	result := slice[0]
	for i := 1; i < len(slice); i++ {
		result *= slice[i]
	}
	return result
}

// toFloat64 辅助函数，将Number类型转换为float64
func toFloat64[T Number](v T) float64 {
	// 使用any进行类型断言
	switch val := any(v).(type) {
	case int:
		return float64(val)
	case int8:
		return float64(val)
	case int16:
		return float64(val)
	case int32:
		return float64(val)
	case int64:
		return float64(val)
	case uint:
		return float64(val)
	case uint8:
		return float64(val)
	case uint16:
		return float64(val)
	case uint32:
		return float64(val)
	case uint64:
		return float64(val)
	case float32:
		return float64(val)
	case float64:
		return val
	default:
		return 0
	}
}

// Average 计算平均值（只支持非复数类型）
func Average[T Number](slice []T) float64 {
	if len(slice) == 0 {
		return 0
	}
	var sum float64
	for _, v := range slice {
		sum += toFloat64(v)
	}
	return sum / float64(len(slice))
}

// Max 找出最大值
func Max[T Number](slice []T) (T, bool) {
	if len(slice) == 0 {
		var zero T
		return zero, false
	}
	max := slice[0]
	for _, v := range slice[1:] {
		if v > max {
			max = v
		}
	}
	return max, true
}

// Min 找出最小值
func Min[T Number](slice []T) (T, bool) {
	if len(slice) == 0 {
		var zero T
		return zero, false
	}
	min := slice[0]
	for _, v := range slice[1:] {
		if v < min {
			min = v
		}
	}
	return min, true
}

// Difference 计算两个切片对应元素的差
func Difference[T ComplexNumber](a, b []T) []T {
	minLen := len(a)
	if len(b) < minLen {
		minLen = len(b)
	}
	result := make([]T, minLen)
	for i := 0; i < minLen; i++ {
		result[i] = a[i] - b[i]
	}
	return result
}

// Map 对切片中每个元素应用函数
func Map[T ComplexNumber](slice []T, fn func(T) T) []T {
	result := make([]T, len(slice))
	for i, v := range slice {
		result[i] = fn(v)
	}
	return result
}

// Filter 过滤切片元素
func Filter[T ComplexNumber](slice []T, predicate func(T) bool) []T {
	result := []T{}
	for _, v := range slice {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

// Reduce 归约操作
func Reduce[T ComplexNumber](slice []T, initial T, fn func(T, T) T) T {
	result := initial
	for _, v := range slice {
		result = fn(result, v)
	}
	return result
}

// Variance 计算方差
func Variance[T Number](slice []T) float64 {
	if len(slice) == 0 {
		return 0
	}
	avg := Average(slice)
	var sum float64
	for _, v := range slice {
		diff := toFloat64(v) - avg
		sum += diff * diff
	}
	return sum / float64(len(slice))
}

// StdDev 计算标准差
func StdDev[T Number](slice []T) float64 {
	return math.Sqrt(Variance(slice))
}

// Median 计算中位数
func Median[T Number](slice []T) float64 {
	if len(slice) == 0 {
		return 0
	}

	// 复制切片以避免修改原始数据
	sorted := make([]float64, len(slice))
	for i, v := range slice {
		sorted[i] = toFloat64(v)
	}

	// 简单的排序（实际项目中可以使用sort.Float64s）
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[i] > sorted[j] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	mid := len(sorted) / 2
	if len(sorted)%2 == 0 {
		return (sorted[mid-1] + sorted[mid]) / 2
	}
	return sorted[mid]
}

// Range 计算极差（最大值-最小值）
func Range[T Number](slice []T) float64 {
	if len(slice) == 0 {
		return 0
	}
	max, _ := Max(slice)
	min, _ := Min(slice)
	return toFloat64(max) - toFloat64(min)
}
