#pragma once
#include <chrono>

using namespace std;

class Stopwatch {
public:
    void start() { t0_ = clock::now(); running_ = true; }
    void stop()  { t1_ = clock::now(); running_ = false; }
    double ms() const {
        auto end = running_ ? clock::now() : t1_;
        return chrono::duration<double, milli>(end - t0_).count();
    }
private:
    using clock = chrono::steady_clock;
    clock::time_point t0_{}, t1_{};
    bool running_ = false;
};