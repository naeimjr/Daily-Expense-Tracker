# Contributing

Thanks for helping improve the Daily Expense Tracker API.

1. Fork the repository and create a focused branch.
2. Keep changes small and explain the learning or user benefit in the pull request.
3. Add or update tests for changed behavior. Use fictional data only.
4. Format and check locally:
   ```sh
   go mod tidy
   go fmt ./...
   go test ./...
   go vet ./...
   ```
5. Never commit `.env`, JWT secrets, database files, real personal details, or real financial records.

Please report security concerns privately to the repository maintainer instead of posting exploitable details in a public issue. This project is an educational starter and is not yet independently security-reviewed.
