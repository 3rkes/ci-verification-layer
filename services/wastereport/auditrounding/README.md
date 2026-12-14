# Synthetic timing audit

From this directory, run `go test -race -count=1 -json ./...` with Go 1.23.
The cases call Summarize, render its text and encode the same report as JSON.
Only measured inputs contribute to the subtotal. Display rounds half up to
hundredths of a minute and uses milliseconds for positive values below 300 ms.
