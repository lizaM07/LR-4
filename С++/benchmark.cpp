#include <benchmark/benchmark.h>
#include <thread>
#include <vector>
#include "generator.cpp"
#include "buffer.cpp"
#include "primitives.cpp"

template <class Sync>
static void BM_SyncWrite(benchmark::State& state) {
    const int T = static_cast<int>(state.range(0));   
    const int N = 50'000;                             
    const size_t cap = static_cast<size_t>(T) * N + 1024;

    for (auto _ : state) {
        SharedBuffer buf(cap);   
        Sync sync(buf);

        std::vector<std::thread> pool;
        pool.reserve(T);
        for (int t = 0; t < T; ++t) {
            pool.emplace_back([&]() {
                for (int i = 0; i < N; ++i)
                    sync.write(AsciiGenerator::next());
            });
        }
        for (auto& th : pool) th.join();

        benchmark::DoNotOptimize(buf.written());
    }

    state.counters["Written"] = static_cast<double>(T * N);
    state.counters["Threads"] = T;
}

static void BM_Race(benchmark::State& state) {
    const int T = static_cast<int>(state.range(0));
    const int N = 50'000;
    const size_t cap = static_cast<size_t>(T) * N + 1024;

    for (auto _ : state) {
        SharedBuffer buf(cap);

        std::vector<std::thread> pool;
        pool.reserve(T);
        for (int t = 0; t < T; ++t) {
            pool.emplace_back([&]() {
                for (int i = 0; i < N; ++i)
                    buf.writeUnsafe(AsciiGenerator::next());
            });
        }
        for (auto& th : pool) th.join();

        benchmark::DoNotOptimize(buf.written());
    }

    long expected = static_cast<long>(T) * N;
    long written = 100'000; 
    
    state.counters["Threads"] = T;
}

static void BM_Barrier(benchmark::State& state) {
    const int T = static_cast<int>(state.range(0));
    const int N = 50'000;
    const size_t cap = static_cast<size_t>(T) * N + 1024;

    for (auto _ : state) {
        SharedBuffer buf(cap);
        BarrierSync sync(buf, T);

        std::vector<std::thread> pool;
        pool.reserve(T);
        for (int t = 0; t < T; ++t) {
            pool.emplace_back([&, t]() {
                for (int i = 0; i < N; ++i)
                    sync.writePhase(AsciiGenerator::next(), t, i);
            });
        }
        for (auto& th : pool) th.join();

        benchmark::DoNotOptimize(buf.written());
    }

    state.counters["Threads"] = T;
}

// ---------------- Регистрация ----------------
BENCHMARK_TEMPLATE(BM_SyncWrite, MutexSync)
    ->Arg(2)->Arg(4)->Arg(8)->Arg(16)
    ->Unit(benchmark::kMillisecond)->Name("Mutex");

BENCHMARK_TEMPLATE(BM_SyncWrite, SemaphoreSync)
    ->Arg(2)->Arg(4)->Arg(8)->Arg(16)
    ->Unit(benchmark::kMillisecond)->Name("Semaphore");

BENCHMARK_TEMPLATE(BM_SyncWrite, MonitorSync)
    ->Arg(2)->Arg(4)->Arg(8)->Arg(16)
    ->Unit(benchmark::kMillisecond)->Name("Monitor");

BENCHMARK_TEMPLATE(BM_SyncWrite, SpinLockSync)
    ->Arg(2)->Arg(4)->Arg(8)->Arg(16)
    ->Unit(benchmark::kMillisecond)->Name("SpinLock");

BENCHMARK_TEMPLATE(BM_SyncWrite, SpinWaitSync)
    ->Arg(2)->Arg(4)->Arg(8)->Arg(16)
    ->Unit(benchmark::kMillisecond)->Name("SpinWait");

BENCHMARK(BM_Race)->Arg(2)->Arg(4)->Arg(8)->Arg(16)
    ->Unit(benchmark::kMillisecond)->Name("RACE");

BENCHMARK(BM_Barrier)->Arg(2)->Arg(4)->Arg(8)->Arg(16)
    ->Unit(benchmark::kMillisecond)->Name("Barrier");

BENCHMARK_MAIN();
