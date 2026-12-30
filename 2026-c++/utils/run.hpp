#pragma once
#include "data.hpp"
#include <chrono>
#include <format>
#include <iostream>
#include <string>

template <typename F>
void runPart(const std::string &day, int part, F runner) {
  const std::string reset = "\033[0m";
  const std::string red = "\033[31m";
  const std::string green = "\033[32m";
  const std::string faint = "\033[2m";

  auto start = std::chrono::steady_clock::now();
  auto result = runner();
  auto end = std::chrono::steady_clock::now();
  std::chrono::duration<double, std::milli> elapsed = end - start;

  std::string expected = readResult(day, part);
  std::string resultStr = std::format("{}", result);

  std::string suffix;
  if (resultStr == expected) {
    suffix = green + "✔︎" + reset + faint + " (" + resultStr + ")" + reset;
  } else {
    suffix = red + "X" + reset + faint + " (got " + resultStr +
             ", expected: " + expected + ")" + reset;
  }

  std::cout << std::format("Part {}: {} {:.3f}ms\n", part, suffix,
                           elapsed.count());
}
