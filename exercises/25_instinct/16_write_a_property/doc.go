// I AM NOT DONE

// A clinic sends text messages. Its phone company takes them in parts of a few bytes, and
// Split cuts a text into such parts. A few examples pass, and nobody trusts them: whoever
// wrote the code also chose the examples, and forgot the same cases in both places.
//
// A property says what is true for every input, so somebody else can choose the inputs.
// It cannot say what the result is, because it does not know the input. It says how the
// result and the input belong together. For a function that sorts, one property is "each
// number is at least as big as the one before", and it takes a second one to refuse a
// function that returns nothing at all.
//
// In 25_instinct/04 you met a fuzz test that somebody else had written. Now you write one:
//
//	func FuzzSort(f *testing.F) {
//		f.Add("3 1 2", 10) // an input to begin with. The fuzzer makes others from it.
//		f.Fuzz(func(t *testing.T, text string, most int) {
//			// call the function, and t.Errorf if a property does not hold
//		})
//	}
//
// Split promises, for every text and every limit of at least 4:
//
//   - The parts, one after the other, are the text, byte for byte.
//   - Each part has at least 1 byte and at most limit bytes.
//   - Each part costs money, so all but the last one have at least limit-3 bytes.
//   - If the text is valid UTF-8, no character is cut in two, so each part is valid too. A
//     phone can send bytes that are not valid. Then only the other three promises hold.
//
// A character in UTF-8 has up to 4 bytes, and utf8.ValidString tells whether a text is
// valid. With a limit below 4, Split returns an error, and only then.
//
// To let the fuzzer search, go to the folder of this exercise and run
//
//	go test -run FuzzSplit -fuzz FuzzSplit -fuzztime 20s
//
// Ask yourself: Which wrong Split would still get past the properties that you have?
//
// Done when: FuzzSplit in parts_test.go takes a text string and a limit int, in this order,
// and
//
//   - it fails on each of the six broken copies of Split, parts_mutant1.go to
//     parts_mutant6.go. check_test.go runs it on them, with inputs of its own.
//   - it passes on Split in parts.go with the same inputs. If it does not, decide which of
//     the two is wrong, and mend that one.
//   - Split keeps its promises.
package writeaproperty
