# API Examples

This document provides examples of how to use the Transaction Routine API.

## Using cURL

### 1. Check API Health

```bash
curl -X GET http://localhost:8080/health
```

### 2. Create an Account

```bash
curl -X POST http://localhost:8080/accounts \
  -H "Content-Type: application/json" \
  -d '{
    "document_number": "12345678900"
  }'
```

Response:
```json
{
  "account_id": 1,
  "document_number": "12345678900"
}
```

### 3. Get Account by ID

```bash
curl -X GET http://localhost:8080/accounts/1
```
### 5. Create a Normal Purchase Transaction

```bash
curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": 1,
    "operation_type_id": 1,
    "amount": 50.00
  }'
```

Response (note the negative amount):
```json
{
  "transaction_id": 1,
  "account_id": 1,
  "operation_type_id": 1,
  "amount": -50.0,
  "event_date": "2026-04-06T10:32:07.7199222Z"
}
```

### 6. Create a Purchase with Installments

```bash
curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": 1,
    "operation_type_id": 2,
    "amount": 100.00
  }'
```

### 7. Create a Withdrawal Transaction

```bash
curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": 1,
    "operation_type_id": 3,
    "amount": 18.70
  }'
```

### 8. Create a Credit Voucher Transaction

```bash
curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": 1,
    "operation_type_id": 4,
    "amount": 123.45
  }'
```

Response (note the positive amount):
```json
{
  "transaction_id": 4,
  "account_id": 1,
  "operation_type_id": 4,
  "amount": 123.45,
  "event_date": "2026-04-06T11:45:30.1234567Z"
}
```

### 9. Get Transaction by ID

```bash
curl -X GET http://localhost:8080/transactions/1
```

### 10. Get All Transactions

```bash
curl -X GET http://localhost:8080/transactions
```

## Using the Test Script

We provide a comprehensive test script that exercises all API endpoints:

```bash
chmod +x test_api.sh
./test_api.sh
```

## Using HTTPie

If you have [HTTPie](https://httpie.io/) installed:

### Create Account
```bash
http POST :8080/accounts document_number=12345678900
```

### Get Account
```bash
http GET :8080/accounts/1
```

### Create Transaction
```bash
http POST :8080/transactions account_id:=1 operation_type_id:=4 amount:=123.45
```

## Using Postman

1. Import the following collection into Postman
2. Set the base URL to `http://localhost:8080`
3. Use the endpoints as documented above

### Postman Collection

You can create a Postman collection with the following endpoints:

- **Health Check**: GET `/health`
- **Create Account**: POST `/accounts`
- **Get Account**: GET `/accounts/:accountId`
- **Create Transaction**: POST `/transactions`

## Complete Workflow Example

Here's a complete workflow demonstrating the application:

```bash
# 1. Start the application
docker-compose up -d

# 2. Wait for it to be ready
sleep 5

# 3. Create an account
ACCOUNT=$(curl -s -X POST http://localhost:8080/accounts \
  -H "Content-Type: application/json" \
  -d '{"document_number": "12345678900"}')

# 4. Extract account ID
ACCOUNT_ID=$(echo $ACCOUNT | jq -r '.account_id')

# 5. Create multiple transactions
curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d "{\"account_id\": $ACCOUNT_ID, \"operation_type_id\": 1, \"amount\": 50.00}"

curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d "{\"account_id\": $ACCOUNT_ID, \"operation_type_id\": 1, \"amount\": 23.50}"

curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d "{\"account_id\": $ACCOUNT_ID, \"operation_type_id\": 1, \"amount\": 18.70}"

curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d "{\"account_id\": $ACCOUNT_ID, \"operation_type_id\": 4, \"amount\": 60.00}"


# 7. Get account details
curl -X GET http://localhost:8080/accounts/$ACCOUNT_ID | jq '.'
```

This will create the exact scenario from the requirements:
- Account with ID 1 and document number 12345678900
- 3 purchase transactions (-50.0, -23.5, -18.7)
- 1 credit voucher transaction (+60.0)
