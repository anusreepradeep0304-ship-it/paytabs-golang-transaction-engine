package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Card struct {
	CardNumber string  `json:"cardNumber"`
	CardHolder string  `json:"cardHolder"`
	PinHash    string  `json:"-"`
	Balance    float64 `json:"balance"`
	Status     string  `json:"status"`
}

type TransactionRequest struct {
	CardNumber string  `json:"cardNumber"`
	PIN        string  `json:"pin"`
	Type       string  `json:"type"`
	Amount     float64 `json:"amount"`
}

type Transaction struct {
	TransactionID string  `json:"transactionId"`
	CardNumber    string  `json:"cardNumber"`
	Type          string  `json:"type"`
	Amount        float64 `json:"amount"`
	Status        string  `json:"status"`
	Timestamp     string  `json:"timestamp"`
}

type APIResponse struct {
	Status   string  `json:"status"`
	RespCode string  `json:"respCode"`
	Message  string  `json:"message"`
	Balance  float64 `json:"balance"`
}

var (
	cards              = make(map[string]Card)
	transactionHistory = make(map[string][]Transaction)
	mu                 sync.Mutex
)

func hashPIN(pin string) string {
	hash := sha256.Sum256([]byte(pin))
	return hex.EncodeToString(hash[:])
}

func sendResponse(w http.ResponseWriter, code int, response APIResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(response)
}

func transactionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendResponse(w, http.StatusMethodNotAllowed, APIResponse{
			Status: "FAILED", RespCode: "12", Message: "POST method required",
		})
		return
	}

	var req TransactionRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		sendResponse(w, http.StatusBadRequest, APIResponse{
			Status: "FAILED", RespCode: "12", Message: "Invalid request",
		})
		return
	}

	if req.Amount <= 0 || (req.Type != "withdraw" && req.Type != "topup") {
		sendResponse(w, http.StatusBadRequest, APIResponse{
			Status: "FAILED", RespCode: "12", Message: "Invalid transaction type or amount",
		})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	card, exists := cards[req.CardNumber]

	if !exists || card.Status != "ACTIVE" {
		sendResponse(w, http.StatusBadRequest, APIResponse{
			Status: "FAILED", RespCode: "05", Message: "Invalid or inactive card",
		})
		return
	}

	if hashPIN(req.PIN) != card.PinHash {
		sendResponse(w, http.StatusUnauthorized, APIResponse{
			Status: "FAILED", RespCode: "06", Message: "Invalid PIN",
		})
		return
	}

	if req.Type == "withdraw" {
		if card.Balance < req.Amount {
			sendResponse(w, http.StatusBadRequest, APIResponse{
				Status: "FAILED", RespCode: "99", Message: "Insufficient balance",
				Balance: card.Balance,
			})
			return
		}
		card.Balance -= req.Amount
	} else {
		card.Balance += req.Amount
	}

	cards[req.CardNumber] = card

	transaction := Transaction{
		TransactionID: fmt.Sprintf("TXN-%d", time.Now().UnixNano()),
		CardNumber:    req.CardNumber,
		Type:          req.Type,
		Amount:        req.Amount,
		Status:        "SUCCESS",
		Timestamp:     time.Now().Format(time.RFC3339),
	}

	transactionHistory[req.CardNumber] = append(
		transactionHistory[req.CardNumber], transaction,
	)

	sendResponse(w, http.StatusOK, APIResponse{
		Status:   "SUCCESS",
		RespCode: "00",
		Message:  "Transaction successful",
		Balance:  card.Balance,
	})
}

func balanceHandler(w http.ResponseWriter, r *http.Request) {
	cardNumber := strings.TrimPrefix(r.URL.Path, "/api/card/balance/")

	mu.Lock()
	card, exists := cards[cardNumber]
	mu.Unlock()

	if !exists || cardNumber == "" {
		sendResponse(w, http.StatusNotFound, APIResponse{
			Status: "FAILED", RespCode: "05", Message: "Card not found",
		})
		return
	}

	sendResponse(w, http.StatusOK, APIResponse{
		Status:   "SUCCESS",
		RespCode: "00",
		Message:  "Balance retrieved",
		Balance:  card.Balance,
	})
}

func historyHandler(w http.ResponseWriter, r *http.Request) {
	cardNumber := strings.TrimPrefix(r.URL.Path, "/api/card/transactions/")

	mu.Lock()
	history := transactionHistory[cardNumber]
	mu.Unlock()

	if _, cardExists := cards[cardNumber]; !cardExists || cardNumber == "" {
		sendResponse(w, http.StatusNotFound, APIResponse{
			Status: "FAILED", RespCode: "05", Message: "Card not found",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(history)
}

func main() {
	// Sample card details from the assessment
	cards["4123456789012345"] = Card{
		CardNumber: "4123456789012345",
		CardHolder: "John Doe",
		PinHash:    hashPIN("1234"),
		Balance:    1000,
		Status:     "ACTIVE",
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprintln(w, "PayTabs Transaction Processing Engine is running!")
	})

	http.HandleFunc("/api/transaction", transactionHandler)
	http.HandleFunc("/api/card/balance/", balanceHandler)
	http.HandleFunc("/api/card/transactions/", historyHandler)

	fmt.Println("Transaction Engine started on port 8080")
	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		fmt.Println("Server error:", err)
	}
}
