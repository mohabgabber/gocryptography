# Go Cryptography

Maintain the CLI and loopback teaching playground for Caesar and Vigenère. main.go handles named commands and the original flag syntax. caesar.go and vigenere.go implement the algorithms, and functions.go holds shared letter mapping and trace logic. web.go embeds the accessible HTML, CSS, and JavaScript and exposes a bounded JSON transform endpoint.

The named commands use A–Z, preserve case, and pass through nonletters. Legacy flags use the archived printable alphabet. Add known-answer and round-trip checks when changing behavior. Verify with go test ./... and go vet ./....

Keep Mohab Gabber's author credit and Email, LinkedIn, and GitHub links in the public-facing interface footer.
