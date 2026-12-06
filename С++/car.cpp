#include <iostream>
#include <vector>
#include <string>
#include <thread>
#include <chrono>
#include <random>
#include <mutex>
#include <algorithm>
#include <iomanip>

using namespace std;

struct Car {
    string brand;
    double price;
    double mileage;
    string body;
    int year;
};

struct Criteria {
    double priceMin;
    double priceMax;
    double maxMileage;
    int minYear;
};

bool matches(const Car& c, const Criteria& cr) {
    return c.price >= cr.priceMin && c.price <= cr.priceMax
        && c.mileage <= cr.maxMileage
        && c.year >= cr.minYear;
}

vector<Car> processSingle(const vector<Car>& cars, const Criteria& cr) {
    vector<Car> result;
    for (const auto& c : cars)
        if (matches(c, cr)) result.push_back(c);
    return result;
}

vector<Car> processMulti(const vector<Car>& cars, const Criteria& cr, int threadsCount) {
    vector<vector<Car>> partial(threadsCount);
    vector<thread> threads;
    size_t n = cars.size();
    size_t chunk = (n + threadsCount - 1) / threadsCount;

    for (int t = 0; t < threadsCount; ++t) {
        size_t begin = t * chunk;
        size_t end = min(begin + chunk, n);
        threads.emplace_back([&, t, begin, end]() {
            partial[t].reserve((end - begin) / 10); 
            for (size_t i = begin; i < end; ++i)
                if (matches(cars[i], cr))
                    partial[t].push_back(cars[i]);
        });
    }
    for (auto& th : threads) th.join();

    vector<Car> result;
    size_t total = 0;
    for (const auto& p : partial) total += p.size();
    result.reserve(total);

    for (auto& p : partial)
        result.insert(result.end(), p.begin(), p.end());
    return result;
}

vector<Car> generateData(size_t n) {
    vector<string> brands = {"Toyota","BMW","Lada","Kia","Ford","Audi","Mazda","Hyundai"};
    vector<string> bodies = {"sedan","hatchback","SUV","wagon","coupe"};
    mt19937 rng(42);
    uniform_real_distribution<double> priceD(300000, 5000000);
    uniform_real_distribution<double> milD(0, 300000);
    uniform_int_distribution<int> yearD(2000, 2024);
    uniform_int_distribution<int> bD(0, brands.size()-1);
    uniform_int_distribution<int> boD(0, bodies.size()-1);

    vector<Car> cars(n);
    for (auto& c : cars) {
        c.brand = brands[bD(rng)];
        c.price = priceD(rng);
        c.mileage = milD(rng);
        c.body = bodies[boD(rng)];
        c.year = yearD(rng);
    }
    return cars;
}

void printResult(const vector<Car>& cars) {
    cout << "Найдено автомобилей: " << cars.size() << "\n";
    for (size_t i = 0; i < cars.size() && i < 20; ++i) {
        const auto& c = cars[i];
        cout << left << setw(10) << c.brand 
             << "| " << setw(10) << c.body 
             << "| " << c.year
             << " | цена: " << fixed << setprecision(0) << c.price
             << " | пробег: " << fixed << setprecision(1) << c.mileage << "\n";
    }
}

int main() {
    setlocale(LC_ALL, "Russian");

    size_t N;
    int threadsCount;
    Criteria cr;

    cout << "Размер массива: "; cin >> N;
    cout << "Количество потоков: "; cin >> threadsCount;
    cout << "Ц1 (мин. цена): "; cin >> cr.priceMin;
    cout << "Ц2 (макс. цена): "; cin >> cr.priceMax;
    cout << "пробег: "; cin >> cr.maxMileage;
    cout << "год: "; cin >> cr.minYear;

    auto cars = generateData(N);

    auto t1 = chrono::high_resolution_clock::now();
    auto res1 = processSingle(cars, cr);
    auto t2 = chrono::high_resolution_clock::now();
    double singleMs = chrono::duration<double, milli>(t2 - t1).count();

    auto t3 = chrono::high_resolution_clock::now();
    auto res2 = processMulti(cars, cr, threadsCount);
    auto t4 = chrono::high_resolution_clock::now();
    double multiMs = chrono::duration<double, milli>(t4 - t3).count();

    cout << "\nВремя однопоточной обработки:  " << singleMs << " мс\n";
    cout << "Время многопоточной обработки: " << multiMs << " мс\n";
    cout << "Ускорение: " << (singleMs / multiMs) << "x\n\n";

    cout << "Результат (многопоточная версия)\n";
    printResult(res2);

    return 0;
}