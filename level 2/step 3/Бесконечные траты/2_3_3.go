package main

import "errors"

var Balance float64 = 0
var (
	errAmount  = errors.New("amount is incorrect")
	errBalance = errors.New("balance is incorrect")
)

func topUpBalance(amount float64) error {
	if amount <= 0 {
		return errAmount
	}
	Balance += amount
	if Balance < 0 {
		return errBalance
	}
	return nil
}
func chargeFromBalance(amount float64) error {
	if amount <= 0 {
		return errAmount
	}
	Balance -= amount
	if Balance < 0 {
		return errBalance
	}
	return nil
}
func TopUpAndGetBalance(amount float64) (float64, error) {
	err := topUpBalance(amount)
	if err != nil {
		return 0, err
	}
	if Balance < 0 {
		return 0, errBalance
	}
	return Balance, nil

}
func ChargeFromAndGetBalance(amount float64) (float64, error) {
	err := chargeFromBalance(amount)
	if err != nil {
		return 0, err
	}
	if Balance < 0 {
		return 0, errBalance
	}
	return Balance, nil

}
