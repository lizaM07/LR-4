#pragma once
#include <atomic>
#include <vector>
#include <cstddef>

using namespace std;

class SharedBuffer {
public:
    explicit SharedBuffer(size_t capacity) : data_(capacity) {}

    void writeUnsafe(char c) {
        int i = index_.load(memory_order_relaxed);       

        for (int k = 0; k < 100; ++k) {
            asm volatile("" ::: "memory");
        }

        int safe_i = i % static_cast<int>(data_.size());

        data_[safe_i] = c;                               
        index_.store(i + 1, memory_order_relaxed);       
        written_++;                                      
    }

    void writeSafe(char c) {
        int i = index_.load(memory_order_relaxed);
        if (i < static_cast<int>(data_.size())) {
            data_[i] = c;
            index_.store(i + 1, memory_order_relaxed);
            written_++;
        }
    }

    void writeAt(int idx, char c) {
        if (idx >= 0 && idx < static_cast<int>(data_.size())) {
            data_[idx] = c;
            written_++;
        }
    }

    long   written()  const { return written_; }
    int    index()    const { return index_.load(memory_order_relaxed); }
    size_t capacity() const { return data_.size(); }

private:
    vector<char> data_;
    atomic<int>  index_{0};   
    long written_ = 0;        
};