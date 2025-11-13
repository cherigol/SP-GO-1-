package main

import "time"

type User struct {
	ID    int
	Name  string
	Email string
	Age   int
}
type Report struct {
	User
	ReportId int
	Date     string
}

func CreateReport(user User, reportDate string) Report {
	reportID := int(time.Now().UnixNano() % 1000000)
	return Report{User: user, ReportId: reportID, Date: reportDate}
}
func GenerateUserReports(users []User, reportdate string) []Report {
	res := make([]Report, len(users))
	for i := 0; i < len(users); i++ {
		res = append(res, CreateReport(users[i], reportdate))
	}
	return res
}
