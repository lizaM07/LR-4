#include <iostream>
#include <iomanip>
#include <vector>
#include <thread>
#include <functional>
#include <chrono>
#include "generator.cpp"
#include "buffer.cpp"
#include "primitives.cpp"
#include "stopwatch.cpp"

using namespace std;

struct Result {
    long written;
    int  finalIndex;
    double ms;
};

Result runExperiment(int threads, int iterations,
                     function<void(char)> writer,
                     SharedBuffer& buf) {
    Stopwatch sw;
    vector<std::thread> pool;
    pool.reserve(threads);

    sw.start();
    for (int t = 0; t < threads; ++t) {
        pool.emplace_back([&, t]() {
            for (int i = 0; i < iterations; ++i)
                writer(AsciiGenerator::next());
        });
    }
    for (auto& th : pool) th.join();
    sw.stop();

    return { buf.written(), buf.index(), sw.ms() };
}

void printHeader() {
    cout << left
              << setw(12) << "Primitive"
              << setw(9)  << "Threads"
              << setw(12) << "Written"
              << setw(12) << "Expected"
              << setw(9)  << "Lost"
              << setw(12) << "Time(ms)"
              << "\n" << string(66, '-') << "\n";
}

void printRow(const string& name, int threads, long written,
              long expected, double ms) {
    cout << left
              << setw(12) << name
              << setw(9)  << threads
              << setw(12) << written
              << setw(12) << expected
              << setw(9)  << (expected - written)
              << fixed << setprecision(3)
              << setw(12) << ms
              << "\n";
}

int main() {
    const vector<int> threadCounts = {2, 4, 8, 16};
    const int iterations = 100'000;

    printHeader();

    for (int T : threadCounts) {
        const long expected = static_cast<long>(T) * iterations;
        const size_t cap = static_cast<size_t>(expected) + 1024;

        {
            SharedBuffer buf(cap);
            auto r = runExperiment(T, iterations,
                [&](char c){ buf.writeUnsafe(c); }, buf);
            printRow("RACE", T, r.written, expected, r.ms);
        }

        {
            SharedBuffer buf(cap);
            MutexSync sync(buf);
            auto r = runExperiment(T, iterations,
                [&](char c){ sync.write(c); }, buf);
            printRow("Mutex", T, r.written, expected, r.ms);
        }

        {
            SharedBuffer buf(cap);
            SemaphoreSync sync(buf);
            auto r = runExperiment(T, iterations,
                [&](char c){ sync.write(c); }, buf);
            printRow("Semaphore", T, r.written, expected, r.ms);
        }

        {
            SharedBuffer buf(cap);
            MonitorSync sync(buf);
            auto r = runExperiment(T, iterations,
                [&](char c){ sync.write(c); }, buf);
            printRow("Monitor", T, r.written, expected, r.ms);
        }

        {
            SharedBuffer buf(cap);
            SpinLockSync sync(buf);
            auto r = runExperiment(T, iterations,
                [&](char c){ sync.write(c); }, buf);
            printRow("SpinLock", T, r.written, expected, r.ms);
        }

        {
            SharedBuffer buf(cap);
            SpinWaitSync sync(buf);
            auto r = runExperiment(T, iterations,
                [&](char c){ sync.write(c); }, buf);
            printRow("SpinWait", T, r.written, expected, r.ms);
        }

        {
            SharedBuffer buf(cap);
            BarrierSync sync(buf, T);
            Stopwatch sw;
            sw.start();
            vector<std::thread> pool;
            for (int t = 0; t < T; ++t) {
                pool.emplace_back([&, t]() {
                    for (int i = 0; i < iterations; ++i)
                        sync.writePhase(AsciiGenerator::next(), t, i);
                });
            }
            for (auto& th : pool) th.join();
            sw.stop();
            printRow("Barrier", T, buf.written(), expected, sw.ms());
        }

        cout << string(66, '-') << "\n";
    }

    return 0;
}