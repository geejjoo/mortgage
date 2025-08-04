// Package service provides business logic for mortgage calculations.
package service

import (
	"fmt"
	"math"
	"mortgage-calculator/internal/modules"
	"sync"
	"time"
)

// MortgageService implements business logic for mortgage operations.
type MortgageService struct {
	results []*modules.MortgageResult
	mutex   sync.RWMutex
	nextID  int64
}

// NewMortgageService creates a new instance of MortgageService.
func NewMortgageService() *MortgageService {
	return &MortgageService{
		results: make([]*modules.MortgageResult, 0),
		nextID:  1,
	}
}

// CalculateAndSave performs mortgage calculation and saves the result.
func (s *MortgageService) CalculateAndSave(request *modules.MortgageRequest) (*modules.MortgageResult, error) {
	result, err := s.calculate(request)
	if err != nil {
		return nil, err
	}

	result.ID = s.getNextID()

	s.mutex.Lock()
	s.results = append(s.results, result)
	s.mutex.Unlock()

	return result, nil
}

// GetAllResults returns all saved calculation results.
func (s *MortgageService) GetAllResults() ([]*modules.MortgageResult, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if len(s.results) == 0 {
		return nil, fmt.Errorf("cache error: %s", modules.ErrEmptyCache)
	}

	results := make([]*modules.MortgageResult, len(s.results))
	copy(results, s.results)

	return results, nil
}

func (s *MortgageService) calculate(request *modules.MortgageRequest) (*modules.MortgageResult, error) {
	rate, err := s.validateAndGetRate(request.Program)
	if err != nil {
		return nil, err
	}

	if err := s.validateInitialPayment(request.ObjectCost, request.InitialPayment); err != nil {
		return nil, err
	}

	loanSum := request.ObjectCost - request.InitialPayment

	monthlyRate := rate / 12 / 100
	monthlyPayment := s.calculateMonthlyPayment(loanSum, monthlyRate, request.Months)

	totalPayment := monthlyPayment * int64(request.Months)
	overpayment := totalPayment - loanSum

	lastPaymentDate := time.Now().AddDate(0, request.Months, 0)

	return &modules.MortgageResult{
		Params: modules.MortgageParams{
			ObjectCost:     request.ObjectCost,
			InitialPayment: request.InitialPayment,
			Months:         request.Months,
		},
		Program: request.Program,
		Aggregates: modules.MortgageAggregates{
			Rate:            rate,
			LoanSum:         loanSum,
			MonthlyPayment:  monthlyPayment,
			Overpayment:     overpayment,
			LastPaymentDate: lastPaymentDate,
		},
	}, nil
}

func (s *MortgageService) validateAndGetRate(program modules.MortgageProgram) (float64, error) {
	programsCount := 0
	var rate float64

	if program.Salary {
		programsCount++
		rate = 8.0
	}
	if program.Military {
		programsCount++
		rate = 9.0
	}
	if program.Base {
		programsCount++
		rate = 10.0
	}

	if programsCount == 0 {
		return 0, fmt.Errorf("validation error: %s", modules.ErrChooseProgram)
	}
	if programsCount > 1 {
		return 0, fmt.Errorf("validation error: %s", modules.ErrChooseOnlyOneProgram)
	}

	return rate, nil
}

func (s *MortgageService) validateInitialPayment(objectCost, initialPayment int64) error {
	minPayment := float64(objectCost) * 0.2
	if float64(initialPayment) < minPayment {
		return fmt.Errorf("validation error: %s", modules.ErrInitialPaymentTooLow)
	}
	return nil
}

func (s *MortgageService) calculateMonthlyPayment(loanSum int64, monthlyRate float64, months int) int64 {
	if monthlyRate == 0 {
		return loanSum / int64(months)
	}

	numerator := monthlyRate * math.Pow(1+monthlyRate, float64(months))
	denominator := math.Pow(1+monthlyRate, float64(months)) - 1

	monthlyPayment := float64(loanSum) * (numerator / denominator)

	return int64(math.Round(monthlyPayment))
}

func (s *MortgageService) getNextID() int64 {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	id := s.nextID
	s.nextID++
	return id
}
