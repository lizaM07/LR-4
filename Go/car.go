package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Car struct {
	Brand   string
	Price   float64
	Mileage float64
	Body    string
	Year    int
}

type Criteria struct {
	PriceMin   float64
	PriceMax   float64
	MaxMileage float64
	MinYear    int
}

func matches(c Car, cr Criteria) bool {
	return c.Price >= cr.PriceMin && c.Price <= cr.PriceMax &&
		c.Mileage <= cr.MaxMileage &&
		c.Year >= cr.MinYear
}

func processSingle(cars []Car, cr Criteria) []Car {
	result := make([]Car, 0)
	for _, c := range cars {
		if matches(c, cr) {
			result = append(result, c)
		}
	}
	return result
}

func processMulti(cars []Car, cr Criteria, threadsCount int) []Car {
	n := len(cars)
	chunk := (n + threadsCount - 1) / threadsCount

	results := make(chan []Car, threadsCount)
	var wg sync.WaitGroup

	for t := 0; t < threadsCount; t++ {
		begin := t * chunk
		end := begin + chunk
		if end > n {
			end = n
		}

		if begin >= n {
			break
		}

		wg.Add(1)
		go func(b, e int) {
			defer wg.Done()
			local := make([]Car, 0)
			for i := b; i < e; i++ {
				if matches(cars[i], cr) {
					local = append(local, cars[i])
				}
			}
			results <- local
		}(begin, end)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	finalResult := make([]Car, 0)
	for res := range results {
		finalResult = append(finalResult, res...)
	}

	return finalResult
}

func generateData(n int) []Car {
	brands := []string{"Toyota", "BMW", "Lada", "Kia", "Ford", "Audi", "Mazda", "Hyundai"}
	bodies := []string{"sedan", "hatchback", "SUV", "wagon", "coupe"}

	rng := rand.New(rand.NewSource(42))

	cars := make([]Car, n)
	for i := 0; i < n; i++ {
		cars[i] = Car{
			Brand:   brands[rng.Intn(len(brands))],
			Price:   300000 + rng.Float64()*(5000000-300000),
			Mileage: rng.Float64() * 300000,
			Body:    bodies[rng.Intn(len(bodies))],
			Year:    2000 + rng.Intn(25),
		}
	}
	return cars
}

func printResult(cars []Car) {
	fmt.Printf("Найдено автомобилей: %d\n", len(cars))
	limit := len(cars)
	if limit > 20 {
		limit = 20
	}
	for i := 0; i < limit; i++ {
		c := cars[i]
		fmt.Printf("%-10s | %-10s | %d | цена: %.0f | пробег: %.1f\n",
			c.Brand, c.Body, c.Year, c.Price, c.Mileage)
	}
}

func main() {
	var N, threadsCount int
	var cr Criteria

	fmt.Print("Размер массива: ")
	fmt.Scan(&N)
	fmt.Print("Количество потоков: ")
	fmt.Scan(&threadsCount)
	fmt.Print("Ц1 (мин. цена): ")
	fmt.Scan(&cr.PriceMin)
	fmt.Print("Ц2 (макс. цена): ")
	fmt.Scan(&cr.PriceMax)
	fmt.Print("Макс. пробег П: ")
	fmt.Scan(&cr.MaxMileage)
	fmt.Print("Мин. год Г: ")
	fmt.Scan(&cr.MinYear)

	cars := generateData(N)

	t1 := time.Now()
	res1 := processSingle(cars, cr)
	t2 := time.Now()
	singleMs := float64(t2.Sub(t1).Microseconds()) / 1000.0

	t3 := time.Now()
	res2 := processMulti(cars, cr, threadsCount)
	t4 := time.Now()
	multiMs := float64(t4.Sub(t3).Microseconds()) / 1000.0

	fmt.Printf("\nВремя однопоточной обработки:  %.2f мс\n", singleMs)
	fmt.Printf("Время многопоточной обработки: %.2f мс\n", multiMs)
	fmt.Printf("Ускорение: %.2fx\n\n", singleMs/multiMs)

	if len(res1) != len(res2) {
		fmt.Printf("ВНИМАНИЕ: разное количество результатов (%d vs %d)!\n", len(res1), len(res2))
	}

	fmt.Println("Результат (многопоточная версия)")
	printResult(res2)
}
