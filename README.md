 ## PayTabs – Transaction Processing Engine Using Go

## 1. Introduction

As part of the PayTabs internship assessment, I developed a basic transaction processing engine using Go.

The idea behind this project is to simulate how simple card transactions are handled. A user should be able to withdraw money, add money to their card, check their available balance and view their previous transactions.

I built the application using Go and its standard library. For now, the card details and transaction records are maintained in memory, without connecting to an external database.

## 2. Tools and Technologies

Here are the technologies I worked with while developing this project:

- **Go:** Used for writing the application and handling the transaction logic.
- **net/http:** Go's built-in package, which I used to create the HTTP server and API endpoints.
- **JSON:** Used to exchange data between the client and the application.
- **SHA-256:** Used to hash the card PIN before storing it.
- **Go Maps:** Used to store card information and transaction history temporarily.

## 3. Understanding the Transaction Flow

Whenever a user sends a transaction request, the application checks a few things before processing it.

The first step is to check whether the card number exists and whether the card is active. Once that is confirmed, the entered PIN is hashed using SHA-256 and compared with the stored PIN hash.

After the card and PIN are verified, the application checks whether the request is for a withdrawal or a top-up.

For a withdrawal, it checks whether the card has enough balance. If the balance is sufficient, the requested amount is deducted. For a top-up, the amount is added to the existing balance.

Whenever a transaction is successful, the updated balance is saved and its details are added to the transaction history.

## 4. Sample Card Used for Testing

I used the sample card details mentioned in the assessment to test the application.

| Field | Value |
|---|---|
| Card Number | 4123456789012345 |
| Card Holder | John Doe |
| PIN | 1234 |
| Initial Balance | 1000 |
| Status | ACTIVE |

The PIN is not stored directly. Instead, the application stores its SHA-256 hash and uses that hash for verification.

## 5. Project Structure

The project currently contains three main files:

```text
Go_Transaction_Engine/
│
├── main.go
├── go.mod
└── README.md
```

- `main.go` – Contains the main program, card details, transaction logic and API functions.
- `go.mod` – Contains the Go module information.
- `README.md` – Explains the project and how to run and test it.

## 6. How to Run the Project

To run the application, Go needs to be installed on the system.

I used the VS Code terminal to run and test the project.

First, open the project folder in the terminal and initialize the Go module if it hasn't already been created:

```bash
go mod init transaction-engine
```

Then run the application using:

```bash
go run main.go
```

If everything is working correctly, the terminal displays:

```text
Transaction Engine started on port 8080
```

The server is then available locally at:

`http://localhost:8080`

## 7. APIs Developed

I implemented three APIs for the main operations required in the project.

### 7.1 Transaction API

**Method:** POST

**Endpoint:** `/api/transaction`

This is the main API of the application. It accepts both withdrawal and top-up requests.

For example, the following request is used to withdraw 200 from the sample card:

```json
{
  "cardNumber": "4123456789012345",
  "pin": "1234",
  "type": "withdraw",
  "amount": 200
}
```

When the request is valid, the application processes the transaction and returns a response similar to this:

```json
{
  "status": "SUCCESS",
  "respCode": "00",
  "message": "Transaction successful",
  "balance": 800
}
```

The balance in this example is 800 because 200 has been deducted from the initial balance of 1000.

### 7.2 Balance API

**Method:** GET

**Endpoint:** `/api/card/balance/{cardNumber}`

I added this API to check the current balance of a card.

For example:

`http://localhost:8080/api/card/balance/4123456789012345`

It returns the latest balance after the transactions have been processed.

### 7.3 Transaction History API

**Method:** GET

**Endpoint:** `/api/card/transactions/{cardNumber}`

This API is used to view the transaction history of a particular card.

It returns details such as the transaction ID, card number, transaction type, amount, status and timestamp.

Only successful transactions are currently added to the history.

## 8. Transaction Response Codes

I used different response codes to make it easier to understand why a transaction was successful or rejected.

| Response Code | Description |
|---|---|
| 00 | Transaction successful |
| 05 | Invalid or inactive card |
| 06 | Invalid PIN |
| 99 | Insufficient balance |
| 12 | Invalid transaction request |

## 9. PIN Security

Since the application deals with card transactions, I included basic PIN protection as part of the implementation.

A few things I followed:

- The PIN is converted into a SHA-256 hash before it is stored.
- The original PIN is not stored in the card details.
- PIN hashes are excluded from the API responses.
- PIN values are not printed in the application logs.
- The card's status is checked before processing a transaction.

## 10. Testing the Application

After completing the main functionality, I tested the APIs through the VS Code PowerShell terminal.

I tried different scenarios to check whether the application was processing valid requests and rejecting invalid ones.

Here are the results from my testing:

| Test Performed | What Happened |
|---|---|
| Starting the server | Server started successfully |
| Withdrawing 200 | Transaction was successful |
| Checking the balance | Updated balance was returned |
| Adding 500 through top-up | Transaction was successful |
| Entering an incorrect PIN | Request was rejected |
| Withdrawing more than the available balance | Request was rejected |
| Entering an invalid card number | Request was rejected |
| Checking transaction history | Successful transactions were displayed |

During testing, I started with a balance of 1000.

- First, I withdrew 200, which brought the balance down to 800.
- Then, I added 500 through a top-up.
- The final balance became 1300.

I also checked the transaction history and confirmed that both successful transactions were recorded.

These tests helped me verify that the main transaction operations and validation checks were working as expected.

## 11. Limitations and Possible Improvements

At the moment, the application stores its data in memory using Go maps. Because of this, the card balance and transaction history will be reset whenever the server is restarted.

If I continue developing this project, I would like to improve it by:

- Connecting it to a database so that transaction records are not lost.
- Adding automated tests for different transaction scenarios.
- Improving input validation and error handling.
- Strengthening the security measures for a production environment.
- Adding more features for monitoring and managing transactions.

## 12. Conclusion

Working on this project helped me understand how a basic transaction processing system can be developed using Go.

I got to work with HTTP APIs, JSON requests, card validation, PIN hashing, balance updates and transaction history. I also tested different scenarios to make sure that the application handled both successful and unsuccessful transactions correctly.

Although this is a basic implementation with in-memory storage, it gave me a good opportunity to apply programming concepts to a practical payment-processing use case.

---

**Project:** PayTabs – Transaction Processing Engine  
**Language:** Go  
**Application:** REST API  
**Storage:** In-memory