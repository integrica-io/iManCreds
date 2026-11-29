# iManage Cloud Keyring Credential Manager

A lightweight Go CLI utility and helper package for securely storing and retrieving `cloudimanage.com` credentials in the operating system's native keyring (macOS Keychain, Windows Credential Manager, or Linux Secret Service).

## Features

* **Interactive CLI prompts** for all required iManage Cloud credentials.
* **Masked secret input** for `ClientSecret` and `Password` using `golang.org/x/term`.
* **Input validation** that rejects empty values and whitespace.
* **Secure OS storage** via `github.com/zalando/go-keyring`, storing credentials as a Base64-encoded JSON payload under the service name `cloudimanage.com`.
* **Programmatic retrieval** via the `getCredentials` package to fetch, Base64-decode, and unmarshal stored credentials into a Go struct.

## Prerequisites

* **Go 1.21+** (required for `log/slog` and `strings.ContainsFunc`)
* A supported OS keyring backend:
  * **macOS:** Keychain
  * **Windows:** Credential Manager
  * **Linux:** Secret Service (e.g., GNOME Keyring / `libsecret`)

## Installation

1. Initialize your Go module (if not already done) and install dependencies:

   ```bash
   go mod init imanage-keyring
   go get github.com/zalando/go-keyring
   go get golang.org/x/term
   ```

2. Build the CLI binary:

   ```bash
   go build -o imanage-keyring main.go
   ```

## Usage

### Storing Credentials (CLI)

Run the compiled binary (or execute directly with `go run`):

```bash
./imanage-keyring
```

You will be prompted to enter the following fields:

| Prompt | JSON Key | Masked Input | Description |
| :--- | :--- | :--- | :--- |
| `CustomerNo` | `cn` | No | iManage customer number |
| `ClientId` | `ci` | No | OAuth client ID |
| `ClientSecret` | `cs` | Yes | OAuth client secret |
| `UserEmail` | `ue` | No | User email address |
| `Username` | `un` | No | Account username (also used as the keyring lookup key) |
| `Password` | `p` | Yes | Account password |

Upon completion, the tool prints:

```text
keyring values stored.
```

### Retrieving Credentials (`getCredentials` Package)

Use the `getCredentials` package to fetch stored credentials by username. `GetCredentials` looks up the entry under the `cloudimanage.com` service, Base64-decodes the payload, and unmarshals the JSON into a `Credentials` struct.

#### Function Signature

```go
func GetCredentials(username string) (Credentials, error)
```

#### Example

```go
package main

import (
	"fmt"
	"log"

	"imanage-keyring/getCredentials"
)

func main() {
	creds, err := getCredentials.GetCredentials("your-username")
	if err != nil {
		log.Fatalf("failed to retrieve credentials: %v", err)
	}

	fmt.Printf("Loaded credentials for %s (CustomerNo: %s)\n", creds.UserEmail, creds.CustomerNo)
}
```

#### Error Handling

`GetCredentials` returns wrapped errors indicating which stage failed:

* **`keyRingGet`**: Failed to retrieve the entry from the OS keyring (e.g., user not found or keyring unavailable).
* **`decodeBase64`**: Failed to Base64-decode the stored value.
* **`unmarshal`**: Failed to parse the decoded JSON into the `Credentials` struct.

## Storage Format

Credentials are stored in the system keyring using:

* **Service:** `cloudimanage.com`
* **User:** `<Username>`
* **Secret:** Base64-encoded JSON string:

```json
{
  "cn": "CustomerNo",
  "ci": "ClientId",
  "cs": "ClientSecret",
  "ue": "UserEmail",
  "un": "Username",
  "p": "Password"
}
```

## Dependencies

* [`github.com/zalando/go-keyring`](https://github.com/zalando/go-keyring) — Cross-platform keyring interface.
* [`golang.org/x/term`](https://pkg.go.dev/golang.org/x/term) — Terminal password reading without echo.

## Notes

* **Whitespace & Empty Values:** Inputs cannot be blank or contain whitespace. If an invalid value is entered, an error message is printed and that field is skipped.
* **Windows Line Endings:** Standard input trims `\n`; on Windows terminals that send `\r\n`, you may want to use `strings.TrimSpace` in `inputScanner` to avoid trailing carriage returns failing validation.