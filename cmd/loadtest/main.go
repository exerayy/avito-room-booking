package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	baseURL     = "http://localhost:8080"
	concurrency = 10
	duration    = 30 * time.Second
)

type Result struct {
	TotalRequests   int
	SuccessRequests int
	FailedRequests  int
	TotalDuration   time.Duration
	AvgLatency      time.Duration
	MinLatency      time.Duration
	MaxLatency      time.Duration
}

func main() {
	fmt.Println("Starting load test...")
	fmt.Printf("Base URL: %s\n", baseURL)
	fmt.Printf("Concurrency: %d\n", concurrency)
	fmt.Printf("Duration: %s\n\n", duration)

	adminToken := getToken("admin")
	userToken := getToken("user")

	roomID := createRoom(adminToken)
	createSchedule(adminToken, roomID)

	fmt.Println("\nLoad Testing: Get Available Slots")
	result := loadTestGetSlots(userToken, roomID)
	printResults(result)

	fmt.Println("\nLoad Testing: List Rooms")
	result = loadTestListRooms(userToken)
	printResults(result)

	fmt.Println("\nLoad test completed!")
}

func getToken(role string) string {
	payload := map[string]string{"role": role}
	body, _ := json.Marshal(payload)

	resp, err := http.Post(baseURL+"/dummyLogin", "application/json", bytes.NewBuffer(body))
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	var tokenResp struct {
		Token string `json:"token"`
	}
	json.NewDecoder(resp.Body).Decode(&tokenResp)
	return tokenResp.Token
}

func createRoom(token string) string {
	payload := map[string]interface{}{
		"name":        "Load Test Room",
		"description": "Room for load testing",
		"capacity":    10,
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", baseURL+"/rooms/create", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	var roomResp struct {
		Room struct {
			ID string `json:"id"`
		} `json:"room"`
	}
	json.NewDecoder(resp.Body).Decode(&roomResp)
	return roomResp.Room.ID
}

func createSchedule(token, roomID string) {
	payload := map[string]interface{}{
		"roomId":     roomID,
		"daysOfWeek": []int{1, 2, 3, 4, 5, 6, 7},
		"startTime":  "09:00",
		"endTime":    "18:00",
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", fmt.Sprintf("%s/rooms/%s/schedule/create", baseURL, roomID), bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, _ := client.Do(req)
	if resp != nil {
		resp.Body.Close()
	}
}

func loadTestGetSlots(token, roomID string) Result {
	tomorrow := time.Now().Add(24 * time.Hour).Format("2006-01-02")
	url := fmt.Sprintf("%s/rooms/%s/slots/list?date=%s", baseURL, roomID, tomorrow)

	return runLoadTest(url, token)
}

func loadTestListRooms(token string) Result {
	url := baseURL + "/rooms/list"
	return runLoadTest(url, token)
}

func runLoadTest(url, token string) Result {
	results := make(chan time.Duration, concurrency*1000)
	errors := make(chan error, concurrency*1000)
	done := make(chan bool)

	startTime := time.Now()

	for i := 0; i < concurrency; i++ {
		go func() {
			client := &http.Client{Timeout: 5 * time.Second}
			for {
				select {
				case <-done:
					return
				default:
					reqStart := time.Now()
					req, _ := http.NewRequest("GET", url, nil)
					req.Header.Set("Authorization", "Bearer "+token)

					resp, err := client.Do(req)
					latency := time.Since(reqStart)

					if err != nil {
						errors <- err
					} else {
						io.Copy(io.Discard, resp.Body)
						resp.Body.Close()
						if resp.StatusCode == http.StatusOK {
							results <- latency
						} else {
							errors <- fmt.Errorf("status code: %d", resp.StatusCode)
						}
					}
				}
			}
		}()
	}

	time.Sleep(duration)
	close(done)
	time.Sleep(100 * time.Millisecond)

	close(results)
	close(errors)

	var latencies []time.Duration
	for latency := range results {
		latencies = append(latencies, latency)
	}

	failedCount := 0
	for range errors {
		failedCount++
	}

	if len(latencies) == 0 {
		return Result{
			TotalRequests:   failedCount,
			SuccessRequests: 0,
			FailedRequests:  failedCount,
			TotalDuration:   time.Since(startTime),
		}
	}

	var totalLatency time.Duration
	minLatency := latencies[0]
	maxLatency := latencies[0]

	for _, latency := range latencies {
		totalLatency += latency
		if latency < minLatency {
			minLatency = latency
		}
		if latency > maxLatency {
			maxLatency = latency
		}
	}

	return Result{
		TotalRequests:   len(latencies) + failedCount,
		SuccessRequests: len(latencies),
		FailedRequests:  failedCount,
		TotalDuration:   time.Since(startTime),
		AvgLatency:      totalLatency / time.Duration(len(latencies)),
		MinLatency:      minLatency,
		MaxLatency:      maxLatency,
	}
}

func printResults(r Result) {
	fmt.Printf("Total Requests:   %d\n", r.TotalRequests)
	fmt.Printf("Success:          %d (%.2f%%)\n", r.SuccessRequests, float64(r.SuccessRequests)/float64(r.TotalRequests)*100)
	fmt.Printf("Failed:           %d (%.2f%%)\n", r.FailedRequests, float64(r.FailedRequests)/float64(r.TotalRequests)*100)
	fmt.Printf("Total Duration:   %s\n", r.TotalDuration)
	fmt.Printf("Requests/sec:     %.2f\n", float64(r.TotalRequests)/r.TotalDuration.Seconds())
	if r.SuccessRequests > 0 {
		fmt.Printf("Avg Latency:      %s\n", r.AvgLatency)
		fmt.Printf("Min Latency:      %s\n", r.MinLatency)
		fmt.Printf("Max Latency:      %s\n", r.MaxLatency)
	}
}
