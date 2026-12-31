module github.com/jbkolaka/fineract-go/account-transfer

go 1.27.0

require (
	github.com/jackc/pgx/v5 v5.14.1
	github.com/jbkolaka/fineract-go/accounting v0.0.0
	github.com/jbkolaka/fineract-go/batch-cob v0.0.0
	github.com/jbkolaka/fineract-go/client-organisation v0.0.0
	github.com/jbkolaka/fineract-go/fineract-common v0.0.0
	github.com/jbkolaka/fineract-go/identity-access v0.0.0
	github.com/jbkolaka/fineract-go/loan v0.0.0
	github.com/jbkolaka/fineract-go/notifications-events v0.0.0
	github.com/jbkolaka/fineract-go/savings-shares v0.0.0
	github.com/shopspring/decimal v1.6.0
	github.com/stretchr/testify v1.12.1
)

require (
	github.com/google/uuid v1.6.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.4 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/crypto v0.62.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)

replace (
	github.com/jbkolaka/fineract-go/accounting => ../accounting
	github.com/jbkolaka/fineract-go/batch-cob => ../batch-cob
	github.com/jbkolaka/fineract-go/client-organisation => ../client-organisation
	github.com/jbkolaka/fineract-go/fineract-common => ../fineract-common
	github.com/jbkolaka/fineract-go/identity-access => ../identity-access
	github.com/jbkolaka/fineract-go/loan => ../loan
	github.com/jbkolaka/fineract-go/notifications-events => ../notifications-events
	github.com/jbkolaka/fineract-go/savings-shares => ../savings-shares
)
