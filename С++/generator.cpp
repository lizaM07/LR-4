#pragma once
#include <random>
#include <thread>

using namespace std;

class AsciiGenerator {
public:
    static char next() {
        thread_local mt19937 rng{
            random_device{}() ^
            static_cast<unsigned>(hash<thread::id>{}(this_thread::get_id()))
        };
        thread_local uniform_int_distribution<int> dist(32, 126);
        return static_cast<char>(dist(rng));
    }
};