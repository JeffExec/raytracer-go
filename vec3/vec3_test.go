package vec3

import (
	"math"
	"testing"
)

func TestNew(t *testing.T) {
	v := New(1, 2, 3)
	if v.X != 1 || v.Y != 2 || v.Z != 3 {
		t.Errorf("New(1, 2, 3) = %v, want {1, 2, 3}", v)
	}
}

func TestAdd(t *testing.T) {
	v1 := New(1, 2, 3)
	v2 := New(4, 5, 6)
	result := v1.Add(v2)
	expected := New(5, 7, 9)
	if result != expected {
		t.Errorf("Add: got %v, want %v", result, expected)
	}
}

func TestSub(t *testing.T) {
	v1 := New(4, 5, 6)
	v2 := New(1, 2, 3)
	result := v1.Sub(v2)
	expected := New(3, 3, 3)
	if result != expected {
		t.Errorf("Sub: got %v, want %v", result, expected)
	}
}

func TestMul(t *testing.T) {
	v := New(1, 2, 3)
	result := v.Mul(2)
	expected := New(2, 4, 6)
	if result != expected {
		t.Errorf("Mul: got %v, want %v", result, expected)
	}
}

func TestDiv(t *testing.T) {
	v := New(2, 4, 6)
	result := v.Div(2)
	expected := New(1, 2, 3)
	if result != expected {
		t.Errorf("Div: got %v, want %v", result, expected)
	}
}

func TestDot(t *testing.T) {
	v1 := New(1, 2, 3)
	v2 := New(4, 5, 6)
	result := v1.Dot(v2)
	expected := 32.0 // 1*4 + 2*5 + 3*6
	if result != expected {
		t.Errorf("Dot: got %v, want %v", result, expected)
	}
}

func TestCross(t *testing.T) {
	v1 := New(1, 0, 0)
	v2 := New(0, 1, 0)
	result := v1.Cross(v2)
	expected := New(0, 0, 1)
	if result != expected {
		t.Errorf("Cross: got %v, want %v", result, expected)
	}
}

func TestLength(t *testing.T) {
	v := New(3, 4, 0)
	result := v.Length()
	expected := 5.0
	if math.Abs(result-expected) > 1e-10 {
		t.Errorf("Length: got %v, want %v", result, expected)
	}
}

func TestLengthSquared(t *testing.T) {
	v := New(3, 4, 0)
	result := v.LengthSquared()
	expected := 25.0
	if result != expected {
		t.Errorf("LengthSquared: got %v, want %v", result, expected)
	}
}

func TestUnit(t *testing.T) {
	v := New(3, 4, 0)
	result := v.Unit()
	if math.Abs(result.Length()-1.0) > 1e-10 {
		t.Errorf("Unit: length = %v, want 1", result.Length())
	}
	// Should preserve direction
	expected := New(0.6, 0.8, 0)
	if math.Abs(result.X-expected.X) > 1e-10 || 
	   math.Abs(result.Y-expected.Y) > 1e-10 ||
	   math.Abs(result.Z-expected.Z) > 1e-10 {
		t.Errorf("Unit: got %v, want %v", result, expected)
	}
}

func TestReflect(t *testing.T) {
	// Ray coming down at 45 degrees, reflecting off horizontal surface
	v := New(1, -1, 0).Unit()
	n := New(0, 1, 0)
	result := v.Reflect(n)
	expected := New(1, 1, 0).Unit()
	
	if math.Abs(result.X-expected.X) > 1e-10 || 
	   math.Abs(result.Y-expected.Y) > 1e-10 {
		t.Errorf("Reflect: got %v, want %v", result, expected)
	}
}

func TestNearZero(t *testing.T) {
	v1 := New(1e-9, 1e-9, 1e-9)
	v2 := New(0.1, 0, 0)
	
	if !v1.NearZero() {
		t.Errorf("NearZero: %v should be near zero", v1)
	}
	if v2.NearZero() {
		t.Errorf("NearZero: %v should not be near zero", v2)
	}
}

func TestLerp(t *testing.T) {
	a := New(0, 0, 0)
	b := New(1, 1, 1)
	
	result := Lerp(a, b, 0.5)
	expected := New(0.5, 0.5, 0.5)
	
	if result != expected {
		t.Errorf("Lerp: got %v, want %v", result, expected)
	}
}

func TestMulVec(t *testing.T) {
	v1 := New(2, 3, 4)
	v2 := New(5, 6, 7)
	result := v1.MulVec(v2)
	expected := New(10, 18, 28)
	if result != expected {
		t.Errorf("MulVec: got %v, want %v", result, expected)
	}
}

func BenchmarkDot(b *testing.B) {
	v1 := New(1, 2, 3)
	v2 := New(4, 5, 6)
	for i := 0; i < b.N; i++ {
		_ = v1.Dot(v2)
	}
}

func BenchmarkCross(b *testing.B) {
	v1 := New(1, 2, 3)
	v2 := New(4, 5, 6)
	for i := 0; i < b.N; i++ {
		_ = v1.Cross(v2)
	}
}

func BenchmarkUnit(b *testing.B) {
	v := New(1, 2, 3)
	for i := 0; i < b.N; i++ {
		_ = v.Unit()
	}
}

func BenchmarkRandomUnitVector(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = RandomUnitVector()
	}
}
