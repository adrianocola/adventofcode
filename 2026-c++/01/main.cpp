#include "utils/data.hpp"
#include "utils/run.hpp"
#include <map>

int part1(std::vector<std::string> input) {
  std::map<std::string, int> map;

  for (const auto &line : input) {
    if (map[line])
      map[line]++;
    else
      map[line] = 1;
  }

  int top3[3];
  for (int i = 0; i < 3; i++) {
    std::string topId;
    int topCount = 0;
    for (const auto &[id, count] : map) {
      if (count > topCount) {
        topCount = count;
        topId = id;
      }
    }

    map.erase(topId);
    top3[i] = std::stoi(topId);
  }

  return top3[0] * top3[1] * top3[2];
}

int main() {
  std::vector<std::string> input = readInputLines("01");

  runPart("01", 1, [&] { return part1(input); });

  return 0;
}
