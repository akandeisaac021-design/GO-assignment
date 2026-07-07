package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// StudentMethods holds the logic for student calculations
type StudentMethods struct{}

// CalculateAge subtracts the birth year from the current year
func (sm StudentMethods) CalculateAge(yearOfBirth int) int {
	currentYear := time.Now().Year()
	return currentYear - yearOfBirth
}

// CalculateGPA processes the GPA based on a total score
func (sm StudentMethods) CalculateGPA(total int) float64 {
	// Example logic: maps a total score out of 100 to a 4.0 GPA scale
	return (float64(total) / 100.0) * 4.0
}

// RegisterForCourse simulates course registration
func (sm StudentMethods) RegisterForCourse() {
	fmt.Println("Registration for course successful!")
}

func main() {
	// Using bufio.Reader to handle full lines with spaces securely
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter your name ==> ")
	nameInput, _ := reader.ReadString('\n')
	name := strings.ToUpper(strings.TrimSpace(nameInput))

	fmt.Print("Enter Your Year of Birth ==> ")
	yearInput, _ := reader.ReadString('\n')
	yearInput = strings.TrimSpace(yearInput)
	yearOfBirth, _ := strconv.Atoi(yearInput)

	fmt.Print("Enter Current Class ==> ")
	classInput, _ := reader.ReadString('\n')
	currentClass := strings.ToUpper(strings.TrimSpace(classInput))

	fmt.Print("Enter your Home-Address ==> ")
	addressInput, _ := reader.ReadString('\n')
	homeAddress := strings.ToLower(strings.TrimSpace(addressInput))

	fmt.Print("Enter Your Phone Number ==> ")
	phoneInput, _ := reader.ReadString('\n')
	phoneNumber := strings.TrimSpace(phoneInput)

	total := 67

	// Instantiate the struct
	studentInfo := StudentMethods{}

	// Prevent unused variable compiler errors by printing them
	_ = name
	_ = currentClass
	_ = homeAddress
	_ = phoneNumber

	fmt.Printf("You are %d Years old\n", studentInfo.CalculateAge(yearOfBirth))
	fmt.Printf("You have a g.p.a of %.2f\n", studentInfo.CalculateGPA(total))
	studentInfo.RegisterForCourse()
}

