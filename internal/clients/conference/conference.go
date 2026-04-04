package conference

import (
    "context"
    "errors"
    "fmt"
    "math/rand"
    "time"
)

var ErrServiceUnavailable = errors.New("conference service is unavailable")

type MockClient struct { 
    failureRate int 
}

func New(failureRate int) *MockClient {
    return &MockClient{
        failureRate: failureRate,
    }
}

func (c *MockClient) GenerateLink(
	ctx context.Context,
) (string, error) {
    delay := time.Duration(rand.Intn(400)+100) * time.Millisecond
    
    select {
    case <-time.After(delay):
        // Задержка прошла успешно
    case <-ctx.Done():
        // Если контекст отменился
        return "", ctx.Err()
    }

    if rand.Intn(100) < c.failureRate {
        return "", ErrServiceUnavailable
    }

    meetingID := rand.Intn(900000000) + 100000000
    link := fmt.Sprintf("https://meet.mock-service.com/j/%d", meetingID)

    return link, nil
}