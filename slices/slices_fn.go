package slices

import "github.com/sonirico/vago/fp"

// Equals compares two slices and returns whether they contain equal elements.
// Two slices are considered equal if they have the same length and corresponding
// elements satisfy the equality function.
func Equals[T any](one, other []T, predicate func(x, y T) bool) (res bool) {
	if len(one) != len(other) {
		return
	}

	res = true

	for idx, otherItem := range other {
		res = predicate(one[idx], otherItem)
		if !res {
			return
		}
	}
	return
}

// IndexOf returns the index of the first element that satisfies the predicate.
// Returns the index where the element was found, or -1 if not found.
func (s Slice[T]) IndexOf(fn func(t T) bool) int {
	return IndexOf(s, fn)
}

// ToMap creates a map from a slice, using the provided function to determine the key
// for each element. The element itself becomes the value in the map.
func ToMap[S ~[]V, V any, K comparable](arr S, predicate func(x V) K) map[K]V {
	res := make(map[K]V, len(arr))

	for _, x := range arr {
		res[predicate(x)] = x
	}

	return res
}

type (
	// WrappedIdx stores an element along with its original index in the slice.
	WrappedIdx[T any] struct {
		value T   // The element value
		idx   int // The original index
	}
)

// ToMapIdx creates a map from a slice, preserving each element's original index.
// Uses the provided function to determine the key for each element.
// The value in the map is a WrappedIdx containing both the element and its original index.
func ToMapIdx[S ~[]V, V any, K comparable](arr S, predicate func(x V) K) map[K]WrappedIdx[V] {
	res := make(map[K]WrappedIdx[V], len(arr))

	for i, x := range arr {
		res[predicate(x)] = WrappedIdx[V]{value: x, idx: i}
	}

	return res
}

// IndexOf returns the index of the first element that satisfies the predicate.
// Returns the index where the element was found, or -1 if not found.
func IndexOf[S ~[]T, T any](arr S, predicate func(t T) bool) (pos int) {
	pos = -1
	for i, x := range arr {
		if predicate(x) {
			pos = i
			return
		}
	}
	return
}

// Contains checks if the slice contains an element that satisfies the predicate.
// Returns true if any element matches the predicate, false otherwise.
func Contains[S ~[]T, T any](arr S, predicate func(t T) bool) bool {
	return IndexOf(arr, predicate) >= 0
}

// Includes checks if the slice contains a specific element using the equality operator.
// Returns true if the element is found, false otherwise.
func Includes[S ~[]T, T comparable](arr S, target T) bool {
	return Contains(arr, func(t T) bool {
		return t == target
	})
}

// Some checks if at least one element in the slice satisfies the predicate.
// Returns true if any element matches the predicate, false otherwise.
// Alias for Contains.
func Some[S ~[]T, T any](arr S, predicate func(t T) bool) bool {
	return Contains(arr, predicate)
}

// Any checks if at least one element in the slice satisfies the predicate.
// Returns true if any element matches the predicate, false otherwise.
// Alias for Contains.
func Any[S ~[]T, T any](arr S, predicate func(t T) bool) bool {
	return Contains(arr, predicate)
}

// All checks if all elements in the slice satisfy the predicate.
// Returns true if all elements match the predicate, false otherwise.
func All[S ~[]T, T any](arr S, predicate func(t T) bool) bool {
	for _, x := range arr {
		if !predicate(x) {
			return false
		}
	}
	return true
}

// Map creates a new slice by applying the transformation function to each element.
// The transformation can change the type of the elements.
func Map[S ~[]T, T, U any](arr S, predicate func(t T) U) []U {
	res := make([]U, 0, len(arr))

	for _, x := range arr {
		res = append(res, predicate(x))
	}

	return res
}

// MapInPlace transforms each element in the slice using the provided function.
// Modifies the slice in place and returns it.
func MapInPlace[S ~[]T, T any](arr S, predicate func(t T) T) S {
	for i, x := range arr {
		arr[i] = predicate(x)
	}

	return arr
}

// Filter creates a new slice containing only the elements that satisfy the predicate.
func Filter[S ~[]T, T any](arr S, predicate func(t T) bool) S {
	res := make(S, 0, len(arr))

	for _, x := range arr {
		if predicate(x) {
			res = append(res, x)
		}
	}

	return res
}

// FilterMapTuple creates a new slice by applying a transformation function that
// also filters elements. The function should return the transformed value and
// a boolean indicating whether to include the element.
func FilterMapTuple[S ~[]T, T, U any](arr S, predicate func(t T) (U, bool)) []U {
	res := make([]U, 0, len(arr))

	for _, x := range arr {
		if mapped, ok := predicate(x); ok {
			res = append(res, mapped)
		}
	}

	return res
}

// FilterMap creates a new slice by applying a transformation function that
// returns an Option. Elements with Some options are included in the result,
// while None options are excluded.
func FilterMap[S ~[]T, T, U any](arr S, predicate func(t T) fp.Option[U]) []U {
	pre := func(t T) (U, bool) {
		return predicate(t).Unwrap()
	}

	return FilterMapTuple(arr, pre)
}

// FilterInPlace modifies the slice in place to contain only elements that
// satisfy the predicate. This is more efficient than Filter when creating
// a new slice is not necessary.
func FilterInPlace[S ~[]T, T any](arr S, predicate func(t T) bool) S {
	n := 0
	for i, x := range arr {
		if predicate(x) {
			if n != i {
				arr[n] = x
			}
			n++
		}
	}

	arr = arr[:n]

	return arr
}

// Reduce compacts the slice into a single value by iteratively applying
// the reduction function to each element. Starts with the zero value.
func Reduce[S ~[]T, T, U any](arr S, p func(T, T) T) (res T) {
	return Fold(arr, p, res)
}

// ReduceSame is a convenience wrapper around Reduce for when the accumulator
// and element types are the same.
func ReduceSame[S ~[]T, T any](arr S, p func(T, T) T) T {
	return Reduce[S, T, T](arr, p)
}

// FoldSame is a convenience wrapper around Fold for when the accumulator
// and element types are the same.
func FoldSame[S ~[]T, T any](arr S, p func(T, T) T, initial T) T {
	return Fold[S, T, T](arr, p, initial)
}

// Fold compacts the slice into a single value by iteratively applying
// the reduction function, starting with the provided initial value.
// The accumulator type can be different from the element type.
func Fold[S ~[]T, T, U any](arr S, p func(U, T) U, initial U) U {
	if len(arr) < 1 {
		return initial
	}

	initial = p(initial, arr[0])

	if len(arr) < 2 {
		return initial
	}

	i := 1

	for i < len(arr) {
		initial = p(initial, arr[i])

		i++
	}

	return initial
}

// Cut removes a sector from slice given lower and upper bounds. Bounds are
// represented as indices of the slice. E.g:
// Cut([1, 2, 3, 4], 1, 2) -> [1, 4]
// Cut([4], 0, 0) -> []
// Cut will returned the original slice without the cut subslice.
func Cut[S ~[]T, T any](arr S, from, to int) S {
	if len(arr) < 1 {
		return arr
	}

	if from < 0 {
		from = 0
	}

	if from >= len(arr) {
		from = len(arr) - 1
	}

	if to < 0 {
		to = 0
	}

	if to >= len(arr) {
		to = len(arr) - 1
	}

	if len(arr) == 1 {
		return arr[:0]
	}

	if from > to {
		// In this case, consider `to` to be the amount to remove from `from`.
		return append(arr[:from], arr[from+to+1:]...)
	}

	return append(arr[:from], arr[to+1:]...)
}

// Append adds an element to the end of the slice and returns the result.
// Unlike the builtin append, this function is explicitly named for clarity.
func Append[S ~[]T, T any](arr S, item T) S {
	return append(arr, item)
}

// AppendVector adds all elements from another slice to the end of this slice.
// Returns the resulting concatenated slice.
func AppendVector[S ~[]T, T any](arr S, items []T) S {
	return append(arr, items...)
}

// Delete removes the element at the specified index without preserving order.
// This provides better performance than DeleteOrder but changes the order of elements.
// If the index is out of bounds, returns the original slice unchanged.
func Delete[S ~[]T, T any](arr S, idx int) S {
	le := len(arr) - 1
	if le < 0 || idx > le || idx < 0 {
		return arr
	}
	var t T
	arr[idx] = arr[le]
	arr[le] = t
	arr = arr[:le]
	return arr
}

// DeleteOrder removes the element at the specified index while preserving order.
// This is slower than Delete but maintains the relative order of the remaining elements.
// If the index is out of bounds, returns the original slice unchanged.
func DeleteOrder[S ~[]T, T any](arr S, idx int) S {
	le := len(arr) - 1
	if le < 0 || idx > le || idx < 0 {
		return arr
	}
	var t T

	if le > 0 {
		copy(arr[idx:], arr[idx+1:])
	}

	arr[le] = t
	arr = arr[:le]
	return arr
}

// Find returns the first element that satisfies the predicate.
// Returns the element and true if found, otherwise the zero value and false.
func Find[S ~[]T, T any](arr S, predicate func(t T) bool) (res T, ok bool) {
	var idx int
	res, idx = FindIdx(arr, predicate)
	ok = idx > -1
	return
}

// FindIdx returns the first element that satisfies the predicate and its index.
// Returns the element and its index if found, otherwise the zero value and -1.
func FindIdx[S ~[]T, T any](arr S, predicate func(t T) bool) (res T, idx int) {
	idx = IndexOf(arr, predicate)
	if idx < 0 {
		return
	}

	res = arr[idx]
	return
}

// ExtractIdx gets and deletes the element at the given position.
// Returns the modified slice, the extracted element, and a success flag.
// If the index is out of bounds, returns the original slice, zero value, and false.
func ExtractIdx[S ~[]T, T any](arr S, idx int) (res S, item T, ok bool) {
	if idx >= len(arr) || idx < 0 {
		return
	}

	ok = true
	item = arr[idx]
	res = Delete(arr, idx)

	return
}

// Extract gets and deletes the first element that matches the predicate.
// Returns the modified slice, the extracted element, and a success flag.
// If no element matches, returns the original slice, zero value, and false.
func Extract[S ~[]T, T any](arr S, predicate func(t T) bool) (S, T, bool) {
	res, idx := FindIdx(arr, predicate)
	if idx < 0 {
		return arr, res, false
	}

	arr = Delete(arr, idx)
	return arr, res, true
}

// Pop deletes and returns the last item from the slice.
// Returns the modified slice, the popped element, and a success flag.
// If the slice is empty, returns the original slice, zero value, and false.
func Pop[S ~[]T, T any](arr S) (res S, item T, ok bool) {
	if len(arr) < 1 {
		return
	}

	var t T
	le := len(arr) - 1
	res = arr[:le]
	item = arr[le]
	ok = true

	arr[le] = t // GC

	return
}

// Peek returns the item at the specified index without modifying the slice.
// Returns the element and true if the index is valid, otherwise the zero value and false.
func Peek[S ~[]T, T any](arr S, idx int) (item T, ok bool) {
	if len(arr) < 1 || idx >= len(arr) {
		return
	}

	item = arr[idx]
	ok = true

	return
}

// PushFront inserts an element at the beginning of the slice.
// Returns the resulting slice with the new element at the front.
func PushFront[S ~[]T, T any](arr S, item T) S {
	return append(S{item}, arr...)
}

// Unshift inserts an element at the beginning of the slice.
// Alias for PushFront, following JavaScript array method naming conventions.
func Unshift[S ~[]T, T any](arr S, item T) S {
	return PushFront(arr, item)
}

// PopFront removes and returns the first element of the slice.
// Returns the modified slice (without the first element), the removed element, and a success flag.
// If the slice is empty, returns the original slice, zero value, and false.
func PopFront[S ~[]T, T any](arr S) (res S, item T, ok bool) {
	if len(arr) < 1 {
		res = arr
		return
	}

	item, res = arr[0], arr[1:]
	ok = true
	return
}

// Shift removes and returns the first element of the slice.
// Alias for PopFront, following JavaScript array method naming conventions.
func Shift[S ~[]T, T any](arr S) (S, T, bool) {
	return PopFront(arr)
}

// Insert places an element at the specified index in the slice.
// Elements at or after the index are shifted to the right.
// Returns the resulting slice with the new element inserted.
// If the index is out of bounds, returns the original slice unchanged.
func Insert[S ~[]T, T any](arr S, item T, idx int) S {
	if arr == nil {
		return S{item}
	}

	if idx < 0 || idx > len(arr) {
		return arr
	}

	return append(arr[:idx], append([]T{item}, arr[idx:]...)...)
}

// InsertVector places a slice of elements at the specified index in the slice.
// Elements at or after the index are shifted to the right.
// Returns the resulting slice with the new elements inserted.
// If the index is out of bounds, returns the original slice unchanged.
func InsertVector[S ~[]T, T any](arr S, items []T, idx int) (res S) {
	if arr == nil {
		res = S(items[:])
		return
	}

	if items == nil || len(items) == 0 {
		res = arr
		return
	}

	if idx < 0 || idx > len(arr) {
		return arr
	}

	return append(arr[:idx], append(items, arr[idx:]...)...)
}

// Copy creates a shallow copy of the slice.
// Returns a new slice with the same elements.
func Copy[S ~[]T, T any](arr S) S {
	if arr == nil {
		return nil
	}

	res := make(S, len(arr))
	copy(res, arr)
	return res
}

// Range iterates over each element in the slice, calling the provided function with
// each element and its index. Iteration stops if the function returns false.
func Range[S ~[]T, T any](arr S, fn func(t T, i int) bool) {
	for i, x := range arr {
		if !fn(x, i) {
			return
		}
	}
}

// ForEach iterates over each element in the slice, calling the provided function
func ForEach[S ~[]T, T any](arr S, fn func(t T)) {
	for _, x := range arr {
		fn(x)
	}
}

// Uniq removes duplicate elements from the slice.
// Returns a new slice with unique elements.
func Uniq[S ~[]T, T comparable](arr S) S {
	if arr == nil {
		return nil
	}

	seen := make(map[T]struct{})
	res := make(S, 0, len(arr))
	for _, x := range arr {
		if _, ok := seen[x]; !ok {
			seen[x] = struct{}{}
			res = append(res, x)
		}
	}
	return res
}

// UniqFn removes duplicate elements from the slice based on a custom equality function.
// Returns a new slice with unique elements.
func UniqFn[S ~[]T, T any](arr S, fn func(a, b T) bool) S {
	if arr == nil {
		return nil
	}

	res := make(S, 0, len(arr))
	for i, x := range arr {
		unique := true
		for j := range i {
			if fn(x, arr[j]) {
				unique = false
				break
			}
		}
		if unique {
			res = append(res, x)
		}
	}
	return res
}

// UniqSorted removes duplicate elements from a sorted slice.
// Returns a new slice with unique elements.
func UniqSorted[S ~[]T, T comparable](arr S) S {
	if arr == nil {
		return nil
	}

	if len(arr) == 0 {
		return S{}
	}

	res := make(S, 0, len(arr))
	res = append(res, arr[0])
	for i := 1; i < len(arr); i++ {
		x := arr[i]
		if x != res[len(res)-1] {
			res = append(res, x)
		}
	}

	return res
}

// UniqSortedFn removes duplicate elements from a sorted slice based on a custom equality function.
// Returns a new slice with unique elements.
func UniqSortedFn[S ~[]T, T any](arr S, fn func(a, b T) bool) S {
	if arr == nil {
		return nil
	}

	if len(arr) == 0 {
		return S{}
	}

	res := make(S, 0, len(arr))
	res = append(res, arr[0])
	for i := 1; i < len(arr); i++ {
		x := arr[i]
		if !fn(x, res[len(res)-1]) {
			res = append(res, x)
		}
	}

	return res
}
