module github.com/jbkolaka/fineract-go/account-transfer

go 1.27.0

require (
	github.com/jbkolaka/fineract-go/fineract-common v0.0.0
	github.com/jackc/pgx/v5 v5.14.1
	github.com/shopspring/decimal v1.6.0
	github.com/stretchr/testify v1.12.1
)

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.4 // indirect
	golang.org/x/sync v0.22.0 // indirect
	golang.org/x/text v0.41.0 // indirect
)

replace github.com/jbkolaka/fineract-go/fineract-common => ../fineract-common
