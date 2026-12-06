#include <array>          
#include <atomic>
#include <chrono>
#include <cstdint>
#include <iostream>
#include <memory>
#include <mutex>
#include <random>
#include <thread>
#include <vector>

using namespace std;

struct Wire {
    atomic<bool> value{false};
    void set(bool v) { value.store(v, memory_order_release); }
    bool get() const { return value.load(memory_order_acquire); }
};

class Fork {
public:
    enum State { PS, PL, PR };

    Wire* x1 = nullptr;    
    Wire* x2 = nullptr;    
    Wire* x3 = nullptr;    
    Wire* x4 = nullptr;    

    Wire* plOut = nullptr; 
    Wire* prOut = nullptr; 

    State state = PS;

    void step() {
        switch (state) {
        case PS:
            if (x1->get()) {
                state = PL;
            } else if (x2->get() && x3->get()) {
                state = PR;
            }
            break;
        case PL:
            if (x2->get()) state = PS;
            break;
        case PR:
            if (x4->get()) state = PS;
            break;
        }
        plOut->set(state == PL);
        prOut->set(state == PR);
    }
};

class Servant {
public:
    enum State { F1, F2 };

    Wire* x5 = nullptr;     
    Wire* x6 = nullptr;     
    Wire* plIn = nullptr;   
    Wire* f2Out = nullptr;  
    Wire* f1Out = nullptr;  
    Wire* y1Out = nullptr;  

    State state = F1;

    void step() {
        switch (state) {
        case F1:
            if (x5->get()) state = F2;
            break;
        case F2:
            if (plIn->get() && x6->get()) {
                state = F1;
                y1Out->set(true);
            }
            break;
        }
        f2Out->set(state == F2);
        f1Out->set(state == F1);
    }
};

class Philosopher {
public:
    Wire* x5 = nullptr;    
    Wire* y1In = nullptr;  
    int id = 0;
    mt19937 rng{random_device{}()};

    void run(atomic<bool>& stop) {
        while (!stop.load(memory_order_acquire)) {
            x5->set(true);

            auto deadline = chrono::steady_clock::now()
                          + chrono::seconds(2);
            while (!y1In->get()) {
                if (chrono::steady_clock::now() > deadline) {
                    x5->set(false);
                    this_thread::sleep_for(
                        chrono::milliseconds(50 + rng() % 150));
                    break;
                }
                this_thread::sleep_for(chrono::milliseconds(1));
            }

            if (y1In->get()) {
                this_thread::sleep_for(
                    chrono::milliseconds(20 + rng() % 80));
                x5->set(false);
                this_thread::sleep_for(
                    chrono::milliseconds(10 + rng() % 100));
            }
        }
        x5->set(false);
    }
};

struct PhilosopherFork {
    Fork fork;
    Servant servant;
    Philosopher phil;

    Wire f2, f1, pl, pr, x5wire, y1wire;

    Wire* in_x3 = nullptr;
    Wire* in_x4 = nullptr;
    Wire* in_x5 = nullptr;
    Wire* out_pr = nullptr;
    Wire* out_f2 = nullptr;
    Wire* out_f1 = nullptr;

    void bindExternal(Wire* x3, Wire* x4,
                      Wire* prOut, Wire* f2o, Wire* f1o,
                      Wire* x5in) {
        in_x3 = x3;
        in_x4 = x4;
        in_x5 = x5in;
        out_pr = prOut;
        out_f2 = f2o;
        out_f1 = f1o;
    }

    void wireInternal() {
        fork.x1 = &f2;
        fork.x2 = &f1;
        fork.x3 = in_x3;
        fork.x4 = in_x4;
        fork.plOut = &pl;
        fork.prOut = &pr;

        servant.x5 = &x5wire;
        servant.x6 = in_x4;
        servant.plIn = &pl;
        servant.f2Out = &f2;
        servant.f1Out = &f1;
        servant.y1Out = &y1wire;

        phil.x5 = &x5wire;
        phil.y1In = &y1wire;
    }

    void step() {
        fork.step();
        servant.step();
        if (out_pr) out_pr->set(pr.get());
        if (out_f2) out_f2->set(servant.state == Servant::F2);
        if (out_f1) out_f1->set(servant.state == Servant::F1);
    }
};

class DoorFilter {
public:
    explicit DoorFilter(int n) : N(n) {}
    bool tryEnter() {
        lock_guard<mutex> lk(m);
        if (active >= N - 1) return false;
        ++active;
        return true;
    }
    void leave() {
        lock_guard<mutex> lk(m);
        if (active > 0) --active;
    }
private:
    int N;
    int active = 0;
    mutex m;
};

class DinnerTable {
public:
    static constexpr int N = 5;

    DinnerTable() : filter(N) {
        for (int i = 0; i < N; ++i) {
            int right = (i - 1 + N) % N;  
            int left  = (i + 1) % N;      

            blocks[i].bindExternal(
                &f2[right],
                &f1[right],
                &pr[i],
                &f2[i],
                &f1[i],
                &pr[left]
            );
            blocks[i].wireInternal();
            blocks[i].phil.id = i;
            blocks[i].phil.x5 = &x5w[i];
            blocks[i].phil.y1In = &y1w[i];
            blocks[i].servant.x5 = &x5w[i];
        }
    }

    void start() {
        stopFlag.store(false, memory_order_release);

        for (int i = 0; i < N; ++i) {
            philsThreads.emplace_back([this, i] {
                blocks[i].phil.run(stopFlag);
            });
        }

        for (int i = 0; i < N; ++i) {
            netThreads.emplace_back([this, i] { blockLoop(i); });
        }
    }

    void stopAll() {
        stopFlag.store(true, memory_order_release);
        for (auto& t : philsThreads) if (t.joinable()) t.join();
        for (auto& t : netThreads)   if (t.joinable()) t.join();
        philsThreads.clear();
        netThreads.clear();
    }

private:
    void blockLoop(int i) {
        auto& b = blocks[i];
        while (!stopFlag.load(memory_order_acquire)) {
            bool entered = filter.tryEnter();
            if (entered) {
                b.step();
                filter.leave();
            } else {
                this_thread::sleep_for(chrono::microseconds(200));
            }
            this_thread::sleep_for(chrono::microseconds(100));
        }
        b.step();
    }

    array<PhilosopherFork, N> blocks;
    array<Wire, N> pr, f2, f1;
    array<Wire, N> x5w, y1w;
    DoorFilter filter;
    atomic<bool> stopFlag{false};
    vector<thread> philsThreads;
    vector<thread> netThreads;
};

int main() {
    cout << "Автоматная сеть: вилка(P) + слуга(F) + философ(D)\n";
    cout << "Запуск на 5 секунд...\n\n";

    DinnerTable table;
    table.start();

    this_thread::sleep_for(chrono::seconds(5));

    table.stopAll();

    cout << "Демонстрация завершена.\n";
    return 0;
}