#pragma once
#include <mutex>
#include <shared_mutex>
#include <semaphore>
#include <barrier>
#include <atomic>
#include <thread>
#include <chrono>
#include "buffer.cpp"

using namespace std;

class MutexSync {
public:
    explicit MutexSync(SharedBuffer& b) : buf_(b) {}
    void write(char c) {
        lock_guard<std::mutex> lk(mtx_);
        buf_.writeSafe(c);
    }
private:
    mutex mtx_;
    SharedBuffer& buf_;
};

class SemaphoreSync {
public:
    explicit SemaphoreSync(SharedBuffer& b) : buf_(b), sem_(1) {}
    void write(char c) {
        sem_.acquire();
        buf_.writeSafe(c);
        sem_.release();
    }
private:
    counting_semaphore<1> sem_;
    SharedBuffer& buf_;
};

class BarrierSync {
public:
    BarrierSync(SharedBuffer& b, int participants)
        : buf_(b), bar_(participants) {}

    void writePhase(char c, int threadId, int iteration) {
        int slot = (threadId * 1000 + iteration) % static_cast<int>(buf_.capacity());
        buf_.writeAt(slot, c);
        bar_.arrive_and_wait();
    }
private:
    SharedBuffer& buf_;
    barrier<> bar_;
};

class SpinLockSync {
public:
    explicit SpinLockSync(SharedBuffer& b) : buf_(b) {}
    void write(char c) {
        while (flag_.load(memory_order_relaxed)) {
            cpu_relax();
        }
        while (flag_.exchange(true, memory_order_acquire)) {
            while (flag_.load(memory_order_relaxed)) {
                cpu_relax();
            }
        }
        buf_.writeSafe(c);
        flag_.store(false, memory_order_release);
    }
private:
    static inline void cpu_relax() {
#if defined(__x86_64__) || defined(__i386__)
        __builtin_ia32_pause();
#elif defined(__aarch64__)
        asm volatile("yield" ::: "memory");
#endif
    }
    atomic<bool> flag_{false};
    SharedBuffer& buf_;
};

class SpinWaitSync {
public:
    explicit SpinWaitSync(SharedBuffer& b) : buf_(b) {}
    void write(char c) {
        int spins = 0;
        while (flag_.exchange(true, memory_order_acquire)) {
            if (++spins < 10) {
                // чистый spin
            } else if (spins < 20) {
                this_thread::yield();
            } else {
                this_thread::sleep_for(chrono::microseconds(50));
            }
        }
        buf_.writeSafe(c);
        flag_.store(false, memory_order_release);
    }
private:
    atomic<bool> flag_{false};
    SharedBuffer& buf_;
};

class MonitorSync {
public:
    explicit MonitorSync(SharedBuffer& b) : buf_(b) {}
    void write(char c) {
        lock_guard<recursive_mutex> lk(mtx_);
        buf_.writeSafe(c);
    }
private:
    recursive_mutex mtx_;
    SharedBuffer& buf_;
};