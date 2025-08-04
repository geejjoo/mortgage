package service

import (
	"mortgage-calculator/internal/modules"
	"testing"
	"time"
)

func TestNewMortgageService(t *testing.T) {
	service := NewMortgageService()
	
	if service == nil {
		t.Fatal("Service should not be nil")
	}
	
	if service.nextID != 1 {
		t.Errorf("Expected nextID to be 1, got %d", service.nextID)
	}
	
	if len(service.results) != 0 {
		t.Errorf("Expected empty results slice, got %d items", len(service.results))
	}
}

func TestCalculateAndSave(t *testing.T) {
	service := NewMortgageService()
	
	request := &modules.MortgageRequest{
		ObjectCost:     5000000,
		InitialPayment: 1000000,
		Months:         240,
		Program: modules.MortgageProgram{
			Base: true,
		},
	}
	
	result, err := service.CalculateAndSave(request)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	if result == nil {
		t.Fatal("Expected result to not be nil")
	}
	
	if result.ID != 1 {
		t.Errorf("Expected ID to be 1, got %d", result.ID)
	}
	
	if result.Aggregates.Rate != 10.0 {
		t.Errorf("Expected rate to be 10.0, got %f", result.Aggregates.Rate)
	}
	
	if result.Aggregates.LoanSum != 4000000 {
		t.Errorf("Expected loan sum to be 4000000, got %d", result.Aggregates.LoanSum)
	}
	
	// Проверяем, что результат сохранен в кеше
	results, err := service.GetAllResults()
	if err != nil {
		t.Fatalf("Expected no error getting results, got %v", err)
	}
	
	if len(results) != 1 {
		t.Errorf("Expected 1 result in cache, got %d", len(results))
	}
}

func TestCalculateAndSave_SalaryProgram(t *testing.T) {
	service := NewMortgageService()
	
	request := &modules.MortgageRequest{
		ObjectCost:     5000000,
		InitialPayment: 1000000,
		Months:         240,
		Program: modules.MortgageProgram{
			Salary: true,
		},
	}
	
	result, err := service.CalculateAndSave(request)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	if result.Aggregates.Rate != 8.0 {
		t.Errorf("Expected rate to be 8.0, got %f", result.Aggregates.Rate)
	}
}

func TestCalculateAndSave_MilitaryProgram(t *testing.T) {
	service := NewMortgageService()
	
	request := &modules.MortgageRequest{
		ObjectCost:     5000000,
		InitialPayment: 1000000,
		Months:         240,
		Program: modules.MortgageProgram{
			Military: true,
		},
	}
	
	result, err := service.CalculateAndSave(request)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	if result.Aggregates.Rate != 9.0 {
		t.Errorf("Expected rate to be 9.0, got %f", result.Aggregates.Rate)
	}
}

func TestCalculateAndSave_NoProgramSelected(t *testing.T) {
	service := NewMortgageService()
	
	request := &modules.MortgageRequest{
		ObjectCost:     5000000,
		InitialPayment: 1000000,
		Months:         240,
		Program: modules.MortgageProgram{},
	}
	
	_, err := service.CalculateAndSave(request)
	if err == nil {
		t.Fatal("Expected error when no program selected")
	}
	
	if err.Error() != "validation error: "+modules.ErrChooseProgram {
		t.Errorf("Expected error 'validation error: %s', got '%s'", modules.ErrChooseProgram, err.Error())
	}
}

func TestCalculateAndSave_MultipleProgramsSelected(t *testing.T) {
	service := NewMortgageService()
	
	request := &modules.MortgageRequest{
		ObjectCost:     5000000,
		InitialPayment: 1000000,
		Months:         240,
		Program: modules.MortgageProgram{
			Salary:   true,
			Military: true,
		},
	}
	
	_, err := service.CalculateAndSave(request)
	if err == nil {
		t.Fatal("Expected error when multiple programs selected")
	}
	
	if err.Error() != "validation error: "+modules.ErrChooseOnlyOneProgram {
		t.Errorf("Expected error 'validation error: %s', got '%s'", modules.ErrChooseOnlyOneProgram, err.Error())
	}
}

func TestCalculateAndSave_InitialPaymentTooLow(t *testing.T) {
	service := NewMortgageService()
	
	request := &modules.MortgageRequest{
		ObjectCost:     5000000,
		InitialPayment: 500000, // 10% вместо 20%
		Months:         240,
		Program: modules.MortgageProgram{
			Base: true,
		},
	}
	
	_, err := service.CalculateAndSave(request)
	if err == nil {
		t.Fatal("Expected error when initial payment is too low")
	}
	
	if err.Error() != "validation error: "+modules.ErrInitialPaymentTooLow {
		t.Errorf("Expected error 'validation error: %s', got '%s'", modules.ErrInitialPaymentTooLow, err.Error())
	}
}

func TestGetAllResults_EmptyCache(t *testing.T) {
	service := NewMortgageService()
	
	results, err := service.GetAllResults()
	if err == nil {
		t.Fatal("Expected error when cache is empty")
	}
	
	if err.Error() != "cache error: "+modules.ErrEmptyCache {
		t.Errorf("Expected error 'cache error: %s', got '%s'", modules.ErrEmptyCache, err.Error())
	}
	
	if results != nil {
		t.Errorf("Expected nil results, got %v", results)
	}
}

func TestGetAllResults_WithData(t *testing.T) {
	service := NewMortgageService()
	
	// Добавляем несколько записей
	request1 := &modules.MortgageRequest{
		ObjectCost:     5000000,
		InitialPayment: 1000000,
		Months:         240,
		Program: modules.MortgageProgram{
			Base: true,
		},
	}
	
	request2 := &modules.MortgageRequest{
		ObjectCost:     3000000,
		InitialPayment: 600000,
		Months:         180,
		Program: modules.MortgageProgram{
			Salary: true,
		},
	}
	
	_, err := service.CalculateAndSave(request1)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	_, err = service.CalculateAndSave(request2)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	results, err := service.GetAllResults()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}
	
	// Проверяем, что результаты разные
	if results[0].ID == results[1].ID {
		t.Error("Expected different IDs for different results")
	}
}

func TestCalculateMonthlyPayment(t *testing.T) {
	service := NewMortgageService()
	
	// Тест с известными значениями
	loanSum := int64(4000000)
	monthlyRate := 10.0 / 12 / 100 // 10% годовых
	months := 240
	
	monthlyPayment := service.calculateMonthlyPayment(loanSum, monthlyRate, months)
	
	// Проверяем, что платеж положительный
	if monthlyPayment <= 0 {
		t.Errorf("Expected positive monthly payment, got %d", monthlyPayment)
	}
	
	// Проверяем, что общая сумма платежей больше суммы кредита
	totalPayment := monthlyPayment * int64(months)
	if totalPayment <= loanSum {
		t.Errorf("Expected total payment to be greater than loan sum")
	}
}

func TestValidateInitialPayment(t *testing.T) {
	service := NewMortgageService()
	
	// Тест с корректным первоначальным взносом (20%)
	err := service.validateInitialPayment(5000000, 1000000)
	if err != nil {
		t.Errorf("Expected no error for valid initial payment, got %v", err)
	}
	
	// Тест с недостаточным первоначальным взносом (10%)
	err = service.validateInitialPayment(5000000, 500000)
	if err == nil {
		t.Fatal("Expected error for insufficient initial payment")
	}
	
	// Тест с нулевым первоначальным взносом
	err = service.validateInitialPayment(5000000, 0)
	if err == nil {
		t.Fatal("Expected error for zero initial payment")
	}
	
	// Тест с первоначальным взносом равным стоимости объекта
	err = service.validateInitialPayment(5000000, 5000000)
	if err != nil {
		t.Errorf("Expected no error for full initial payment, got %v", err)
	}
}

func TestGetNextID(t *testing.T) {
	service := NewMortgageService()
	
	// Проверяем, что ID увеличивается
	id1 := service.getNextID()
	id2 := service.getNextID()
	id3 := service.getNextID()
	
	if id1 != 1 {
		t.Errorf("Expected first ID to be 1, got %d", id1)
	}
	
	if id2 != 2 {
		t.Errorf("Expected second ID to be 2, got %d", id2)
	}
	
	if id3 != 3 {
		t.Errorf("Expected third ID to be 3, got %d", id3)
	}
}

func TestCalculate_LastPaymentDate(t *testing.T) {
	service := NewMortgageService()
	
	request := &modules.MortgageRequest{
		ObjectCost:     5000000,
		InitialPayment: 1000000,
		Months:         240,
		Program: modules.MortgageProgram{
			Base: true,
		},
	}
	
	result, err := service.calculate(request)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	// Проверяем, что дата последнего платежа в будущем
	expectedDate := time.Now().AddDate(0, 240, 0)
	tolerance := time.Hour * 24 // допуск в 1 день
	
	if result.Aggregates.LastPaymentDate.Before(expectedDate.Add(-tolerance)) ||
		result.Aggregates.LastPaymentDate.After(expectedDate.Add(tolerance)) {
		t.Errorf("Expected last payment date to be around %v, got %v", 
			expectedDate, result.Aggregates.LastPaymentDate)
	}
} 