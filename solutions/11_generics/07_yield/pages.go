// You write an iterator by returning a function that takes yield and calls
// it once per value. yield returns false when the loop body has stopped
// (break, return). Your function must then stop too. If it calls yield
// again after false, the program panics.
//
//	func Countdown(from int) iter.Seq[int] {
//		return func(yield func(int) bool) {
//			for i := from; i > 0; i-- {
//				if !yield(i) {
//					return
//				}
//			}
//		}
//	}
//
// iter.Seq2[K, V] is the same with two values per step, like range over a map.
//
// TODO:
//  1. Run the exercise and read the panic from the test that breaks early.
//  2. Fix Pages so it stops when yield returns false.
package pages

import "iter"

// Pages yields an (offset, limit) pair for each page needed to fetch
// total rows, size rows at a time.
func Pages(total, size int) iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for offset := 0; offset < total; offset += size {
			if !yield(offset, min(size, total-offset)) {
				return
			}
		}
	}
}
