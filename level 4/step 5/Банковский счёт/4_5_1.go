package main

import "errors"

type Account struct {
	balance float64
	owner   string
}

func (a *Account) SetBalance(value float64) error {
	if value >= 0 {
		a.balance = value
		return nil
	} else {
		return errors.New("ERROR")
	}
}
func (a Account) GetBalance() float64 {
	return a.balance
}
func (a *Account) Deposit(value float64) error {
	if value >= 0 {
		a.balance += value
		return nil
	} else {
		return errors.New("ERROR")
	}
}
func (a *Account) Withdraw(value float64) error {
	if value > 0 && value < a.balance {
		a.balance -= value
		return nil
	} else {
		return errors.New("ERROR")
	}
}

func NewAccount(owner string) *Account {
	return &Account{balance: 0, owner: owner}
}
