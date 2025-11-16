package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Data struct {
	IP   string    `json:"ip"`
	Time time.Time `json:"time"`
}

type IPInfo struct {
	Country   string  `json:"Country"`
	City      string  `json:"City"`
	Latitude  float64 `json:"Latitude"`
	Longitude float64 `json:"Longitude"`
	IP        string  `json:"IP"`
}

type Result struct {
	IPInfo IPInfo    `json:"IPInfo"`
	Time   time.Time `json:"time"`
}

type Mutex struct {
	Result []*Result
	wg     *sync.WaitGroup
	lock   *sync.Mutex
}

func readFile() ([]Data, error) {
	data, err := ioutil.ReadFile("./data.json")
	if err != nil {
		return nil, err
	}
	var result []Data
	err = json.Unmarshal(data, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}
func getIPAddress(data []Data) ([]*Result, error) {
	result := make(chan Result)
	done := make(chan struct{})

	go func() {
		defer close(result)
		var wg sync.WaitGroup
		for _, elem := range data {
			wg.Add(1)
			go func(elem Data) {
				defer wg.Done()
				fetchIPInfo(elem, result)
			}(elem)
		}
		wg.Wait()
		close(done)
	}()

	var res []*Result
	for r := range result {
		res = append(res, &r)
	}

	<-done // Wait until all results are received

	return res, nil
}

func fetchIPInfo(data Data, result chan<- Result) {
	// defer mutex.wg.Done()
	uri := fmt.Sprintf("https://api.hostip.info/get_html.php?ip=%s&position=true", data.IP)
	response, err := http.Get(uri)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer response.Body.Close()
	res, err := ioutil.ReadAll(response.Body)
	if err != nil {
		fmt.Println(err)
		return
	}

	lines := strings.Split(string(res), "\n")
	ipAddressLine := ""
	countryLine := ""
	cityLine := ""
	latitudeLine := ""
	longitudeLine := ""
	for _, line := range lines {
		if strings.HasPrefix(line, "IP:") {
			ipAddressLine = line
		} else if strings.HasPrefix(line, "Country:") {
			countryLine = line
		} else if strings.HasPrefix(line, "City:") {
			cityLine = line
		} else if strings.HasPrefix(line, "Latitude:") {
			latitudeLine = line
		} else if strings.HasPrefix(line, "Longitude:") {
			longitudeLine = line
		}
	}

	if ipAddressLine != "" && countryLine != "" && cityLine != "" && latitudeLine != "" && longitudeLine != "" {
		ipAddress := strings.TrimSpace(strings.Split(ipAddressLine, ":")[1])
		country := strings.TrimSpace(strings.Split(countryLine, ":")[1])
		city := strings.TrimSpace(strings.Split(cityLine, ":")[1])
		latitudeStr := strings.TrimSpace(strings.Split(latitudeLine, ":")[1])
		latitude, err := strconv.ParseFloat(latitudeStr, 64)
		if err != nil {
			fmt.Println(err)
			return
		}
		longitudeStr := strings.TrimSpace(strings.Split(longitudeLine, ":")[1])
		longitude, err := strconv.ParseFloat(longitudeStr, 64)
		if err != nil {
			fmt.Println(err)
			return
		}
		res := Result{
			IPInfo: IPInfo{
				Country:   country,
				City:      city,
				Latitude:  latitude,
				Longitude: longitude,
				IP:        ipAddress,
			},
			Time: data.Time,
		}
		result <- res
		// mutex.lock.Lock()
		// mutex.Result = append(mutex.Result, &res)
		// mutex.lock.Unlock()
	}
}

func main() {
	data, err := readFile()
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
	result, err := getIPAddress(data)
	if err != nil {
		fmt.Println("Error fetching IP addresses:", err)
		return
	}
	output, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("Error marshalling JSON:", err)
		return
	}
	err = ioutil.WriteFile("output.json", output, 0644)
	if err != nil {
		fmt.Println("Error writing output file:", err)
		return
	}
	fmt.Println("Output written to output.json")
}
