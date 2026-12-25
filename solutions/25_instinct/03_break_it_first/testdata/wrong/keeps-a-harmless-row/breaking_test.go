// Wrong: one of the rows is a price that the original gets right.

package breakitfirst

// breaking holds your inputs. Each must fail on the original ParseCents
// and pass once you have fixed it.
var breaking = []row{
	{in: "12.5", want: 1250},     // one decimal digit means tenths
	{in: "-3.25", want: -325},    // the sign applies to the cents too
	{in: "1.999", wantErr: true}, // a third digit is not a cent
	{in: "2.-5", wantErr: true},  // Atoi accepts a sign after the dot
	{in: "4.20", want: 420},
	{in: "4.", wantErr: true}, // a dot with nothing after it
}
