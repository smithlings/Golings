# Key

## 1
verdict: fine
cue: breaking-change
A program with one job and 600 lines needs one package. The file names say where to look, and
go install works with the module path alone. Directories would add import lines and exported
names, and nobody would find anything sooner.

People reach for cmd/ and internal/ because large projects have them. Both answer a question
that this program does not have: which of several commands, and what others may import. Nobody
can import package main, so its files can move at any time without breaking anybody. Split it
on the day it starts to do a second job. In real reviews, "not professional" often means "not
like the last project I saw".

## 2
verdict: broken
cue: weak-test
A go.mod starts a new module. The three dots mean all packages of this module, so go test
./... at the top runs the tests of orders and does not even mention pricelist. A price list
that is read wrongly passes the build server.

The reason for the second go.mod is a good one, and many repositories do it. But then each
module needs a go test of its own on the build server. Nothing warns you: a test that is not
run looks just like one that passes. In a real project, count the packages that go test
prints, and compare them with the directories.

## 3
verdict: fine
cue: breaking-change
The package is still at the root, so its import path is still example.org/roman and every
program that uses it builds as before. The command has a directory of its own because one
directory holds one package, and the root is taken.

cmd/ for a single command looks like too much. It would be if there were nothing but the
command, which could then stay at the root. Here the import path is what others depend on. To
put the command at the root and the package into roman/ would have changed that path for
everybody. The command is installed with go install example.org/roman/cmd/roman@latest.

## 4
verdict: broken
cue: breaking-change
Place in the package orders calls mail.Receipt, so orders imports mail. With this change mail
imports orders. Go refuses that with "import cycle not allowed", and neither package builds.

In the diff you only see mail.go, and that file has no mistake in it. The other half of the
circle is in a file that nobody touched. When an exported function gets a type from another
package, look at who calls it. Here the caller is that very package. There are several ways
out. Keep the plain arguments, declare a small type in mail with what a receipt shows, or let
main call both, so that orders does not know about mails. In real projects this often comes
up when a big package has just been split in two.

## 5
verdict: broken
cue: breaking-change
A package under example.org/shop/internal can be imported by code whose path begins with
example.org/shop. The path of this program is example.org/labels. The build stops with "use of
internal package not allowed".

It looks fine because labels is in the same repository, even next to internal/. The directory
does not count, only the module path in go.mod does. If labels had no go.mod of its own, its
path would be example.org/shop/labels and the import would work. In real repositories with
several modules, this turns up when somebody moves a command into a module of its own.

## 6
verdict: fine
cue: breaking-change
The path of this program is example.org/shop/stickers. That is below example.org/shop, so it
may import what is in example.org/shop/internal, also from another repository. Go compares
import paths and knows nothing about repositories or teams.

Two repositories look like two strangers. The Go team uses this itself: the module
golang.org/x/tools/gopls imports packages from golang.org/x/tools/internal. There is a price.
Whoever changes barcode in the shop does not see in that repository that somebody else needs
it, and learns about it when stickers takes the next version of the shop.

## 7
verdict: broken
cue: breaking-change
Whoever finds moneytest can import example.org/money/moneytest, and some people will. From
then on a change to Amounts breaks their tests, and the team wanted to be free to change it.

The comment says "our own tests", but no compiler reads comments. In internal/moneytest the
helpers would work for all packages of this library, and other modules would be refused. A
package of test helpers can also be a feature: the standard library has net/http/httptest for
everybody. Then it is a promise like Parse and Format. In a real library, look through the
list of packages before the first release, because taking one away later breaks somebody.

## 8
verdict: depends
cue: breaking-change
The fact that flips it is whether the package customers uses Order. After the move, orders
imports customers, because an Order has a Customer in it. If customers has, for example, a
function that takes a list of orders, it has to import orders, and the program no longer
builds: import cycle not allowed.

If customers knows nothing about orders, the plan works and is an improvement, since each type
is then next to the code that uses it. models had one real use: two packages could share
types without importing each other. Before you remove such a package, look at which types
name each other, and who needs both. In real programs the answer is often to put customers
and orders into one package, because they belong together.
