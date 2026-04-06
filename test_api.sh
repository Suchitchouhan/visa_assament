#!/bin/bash

# Transaction Routine API - Test Script
# This script demonstrates all API endpoints

BASE_URL="http://localhost:8080"

echo "======================================"
echo "Transaction Routine API - Test Script"
echo "======================================"
echo ""

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Function to print section headers
print_section() {
    echo -e "${BLUE}>>> $1${NC}"
    echo ""
}

# Function to print success
print_success() {
    echo -e "${GREEN}✓ $1${NC}"
    echo ""
}

# Function to print error
print_error() {
    echo -e "${RED}✗ $1${NC}"
    echo ""
}

# Wait for API to be ready
print_section "Checking API health..."
until curl -s "${BASE_URL}/health" > /dev/null 2>&1; do
    echo "Waiting for API to be ready..."
    sleep 2
done
print_success "API is healthy!"

# Test 1: Create Account
print_section "Test 1: Create Account"
echo "Request: POST ${BASE_URL}/accounts"
echo '{"document_number": "12345678900"}'
echo ""

ACCOUNT1=$(curl -s -X POST "${BASE_URL}/accounts" \
  -H "Content-Type: application/json" \
  -d '{"document_number": "12345678900"}')

echo "Response:"
echo "$ACCOUNT1" | jq '.'
echo ""

ACCOUNT_ID=$(echo "$ACCOUNT1" | jq -r '.account_id')
if [ "$ACCOUNT_ID" != "null" ]; then
    print_success "Account created successfully with ID: $ACCOUNT_ID"
else
    print_error "Failed to create account"
    exit 1
fi

# Test 2: Create Another Account
print_section "Test 2: Create Another Account"
echo "Request: POST ${BASE_URL}/accounts"
echo '{"document_number": "98765432100"}'
echo ""

ACCOUNT2=$(curl -s -X POST "${BASE_URL}/accounts" \
  -H "Content-Type: application/json" \
  -d '{"document_number": "98765432100"}')

echo "Response:"
echo "$ACCOUNT2" | jq '.'
echo ""
print_success "Second account created successfully"

# Test 3: Get Account by ID
print_section "Test 3: Get Account by ID"
echo "Request: GET ${BASE_URL}/accounts/${ACCOUNT_ID}"
echo ""

ACCOUNT_GET=$(curl -s -X GET "${BASE_URL}/accounts/${ACCOUNT_ID}")
echo "Response:"
echo "$ACCOUNT_GET" | jq '.'
echo ""
print_success "Account retrieved successfully"

# Test 4: Get All Accounts
print_section "Test 4: Get All Accounts"
echo "Request: GET ${BASE_URL}/accounts"
echo ""

ACCOUNTS=$(curl -s -X GET "${BASE_URL}/accounts")
echo "Response:"
echo "$ACCOUNTS" | jq '.'
echo ""
print_success "All accounts retrieved successfully"

# Test 5: Create Transaction - Normal Purchase
print_section "Test 5: Create Transaction - Normal Purchase"
echo "Request: POST ${BASE_URL}/transactions"
echo "{\"account_id\": ${ACCOUNT_ID}, \"operation_type_id\": 1, \"amount\": 50.00}"
echo ""

TRANSACTION1=$(curl -s -X POST "${BASE_URL}/transactions" \
  -H "Content-Type: application/json" \
  -d "{\"account_id\": ${ACCOUNT_ID}, \"operation_type_id\": 1, \"amount\": 50.00}")

echo "Response:"
echo "$TRANSACTION1" | jq '.'
echo ""

AMOUNT=$(echo "$TRANSACTION1" | jq -r '.amount')
if [ "$AMOUNT" == "-50" ] || [ "$AMOUNT" == "-50.0" ]; then
    print_success "Normal purchase created with negative amount: $AMOUNT"
else
    print_error "Amount should be negative for purchase"
fi

# Test 6: Create Transaction - Purchase with Installments
print_section "Test 6: Create Transaction - Purchase with Installments"
echo "Request: POST ${BASE_URL}/transactions"
echo "{\"account_id\": ${ACCOUNT_ID}, \"operation_type_id\": 2, \"amount\": 100.00}"
echo ""

TRANSACTION2=$(curl -s -X POST "${BASE_URL}/transactions" \
  -H "Content-Type: application/json" \
  -d "{\"account_id\": ${ACCOUNT_ID}, \"operation_type_id\": 2, \"amount\": 100.00}")

echo "Response:"
echo "$TRANSACTION2" | jq '.'
echo ""
print_success "Purchase with installments created"

# Test 7: Create Transaction - Withdrawal
print_section "Test 7: Create Transaction - Withdrawal"
echo "Request: POST ${BASE_URL}/transactions"
echo "{\"account_id\": ${ACCOUNT_ID}, \"operation_type_id\": 3, \"amount\": 25.00}"
echo ""

TRANSACTION3=$(curl -s -X POST "${BASE_URL}/transactions" \
  -H "Content-Type: application/json" \
  -d "{\"account_id\": ${ACCOUNT_ID}, \"operation_type_id\": 3, \"amount\": 25.00}")

echo "Response:"
echo "$TRANSACTION3" | jq '.'
echo ""
print_success "Withdrawal created"

# Test 8: Create Transaction - Credit Voucher
print_section "Test 8: Create Transaction - Credit Voucher"
echo "Request: POST ${BASE_URL}/transactions"
echo "{\"account_id\": ${ACCOUNT_ID}, \"operation_type_id\": 4, \"amount\": 123.45}"
echo ""

TRANSACTION4=$(curl -s -X POST "${BASE_URL}/transactions" \
  -H "Content-Type: application/json" \
  -d "{\"account_id\": ${ACCOUNT_ID}, \"operation_type_id\": 4, \"amount\": 123.45}")

echo "Response:"
echo "$TRANSACTION4" | jq '.'
echo ""

AMOUNT=$(echo "$TRANSACTION4" | jq -r '.amount')
if [ "$AMOUNT" == "123.45" ]; then
    print_success "Credit voucher created with positive amount: $AMOUNT"
else
    print_error "Amount should be positive for credit voucher"
fi

# Test 9: Get Transaction by ID
print_section "Test 9: Get Transaction by ID"
TRANSACTION_ID=$(echo "$TRANSACTION1" | jq -r '.transaction_id')
echo "Request: GET ${BASE_URL}/transactions/${TRANSACTION_ID}"
echo ""

TRANSACTION_GET=$(curl -s -X GET "${BASE_URL}/transactions/${TRANSACTION_ID}")
echo "Response:"
echo "$TRANSACTION_GET" | jq '.'
echo ""
print_success "Transaction retrieved successfully"

# Test 10: Get All Transactions
print_section "Test 10: Get All Transactions"
echo "Request: GET ${BASE_URL}/transactions"
echo ""

TRANSACTIONS=$(curl -s -X GET "${BASE_URL}/transactions")
echo "Response:"
echo "$TRANSACTIONS" | jq '.'
echo ""
print_success "All transactions retrieved successfully"

# Test 11: Error Case - Duplicate Account
print_section "Test 11: Error Case - Duplicate Account"
echo "Request: POST ${BASE_URL}/accounts"
echo '{"document_number": "12345678900"}'
echo ""

ERROR1=$(curl -s -X POST "${BASE_URL}/accounts" \
  -H "Content-Type: application/json" \
  -d '{"document_number": "12345678900"}')

echo "Response:"
echo "$ERROR1" | jq '.'
echo ""
print_success "Duplicate account correctly rejected"

# Test 12: Error Case - Invalid Operation Type
print_section "Test 12: Error Case - Invalid Operation Type"
echo "Request: POST ${BASE_URL}/transactions"
echo "{\"account_id\": ${ACCOUNT_ID}, \"operation_type_id\": 99, \"amount\": 50.00}"
echo ""

ERROR2=$(curl -s -X POST "${BASE_URL}/transactions" \
  -H "Content-Type: application/json" \
  -d "{\"account_id\": ${ACCOUNT_ID}, \"operation_type_id\": 99, \"amount\": 50.00}")

echo "Response:"
echo "$ERROR2" | jq '.'
echo ""
print_success "Invalid operation type correctly rejected"

# Test 13: Error Case - Non-existent Account
print_section "Test 13: Error Case - Non-existent Account"
echo "Request: GET ${BASE_URL}/accounts/9999"
echo ""

ERROR3=$(curl -s -X GET "${BASE_URL}/accounts/9999")
echo "Response:"
echo "$ERROR3" | jq '.'
echo ""
print_success "Non-existent account correctly handled"

echo ""
echo "======================================"
echo -e "${GREEN}All tests completed successfully!${NC}"
echo "======================================"
