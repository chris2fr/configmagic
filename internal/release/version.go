// Package release holds the number of the version being worked on. Raise it when a release is
// out: the release workflow refuses a tag that says otherwise.
package release

// Number is that version; its release is tagged "v" + Number.
const Number = "0.4.0-rc2"

// Dev is what a program built without the release's settings calls itself. The suffix keeps it
// from being taken for the release, and from looking for updates.
const Dev = "v" + Number + "-dev"
