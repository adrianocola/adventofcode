#pragma once
#include <cstdlib>
#include <fstream>
#include <iostream>
#include <sstream>
#include <string>
#include <vector>

// "inline" lets more than one .cpp include these functions

inline std::ifstream readFile(const std::string &filePath) {
  std::string path = "../data/2026/" + filePath;
  std::ifstream file(path);

  if (!file) {
    std::cerr << "Error: Could not open file \"" + path + "\".\n";
    std::exit(1);
  }

  return file;
}

inline std::string readInput(const std::string &day) {
  std::ifstream file = readFile(day + "/input.txt");

  std::ostringstream buffer;
  buffer << file.rdbuf();
  return buffer.str();
}

inline std::vector<std::string>
readInputLines(const std::string &day) {
  std::ifstream file = readFile(day + "/input.txt");

  std::string line;
  std::vector<std::string> input;
  while (std::getline(file, line)) {
    input.push_back(line);
  }

  return input;
}

inline std::string readResult(const std::string &day, const int &part) {
  std::ifstream file("../data/2026/" + day + "/part" + std::to_string(part) +
                     ".txt");
  if (!file) {
    return "<missing>";
  }

  std::string result;
  std::getline(file, result);
  return result;
}
