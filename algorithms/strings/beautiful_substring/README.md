# Exercise 5: Beautiful Substring

Given a string containing English letters and digits, return the length of its longest **beautiful substring**. Return `0` if none exists.

A substring is a contiguous sequence of characters. It is beautiful when:

- It contains each English vowel (`a`, `e`, `i`, `o`, and `u`) at least once.
- Its letters are in alphabetical order from left to right. Repeated letters are allowed.

Digits cannot be part of a beautiful substring. Treat letters as lowercase English letters, as in the supplied examples.

Examples:

```text
Input:  "aeiou"
Output: 5

Input:  "aaaaa"
Output: 0

Input:  "abcdeiaaioaaaeiiioouuu"
Output: 13
```

Implement `CodingChallenge` in `exercise5.go`. The starter returns an empty string; replace it with your solution. The function returns a string because that is the challenge platform's required signature, even though the result represents a number.

Think about how to track the current nondecreasing run and the most recent position of each vowel. Aim for one pass over the input and constant extra space. Add tests when you are ready to check your solution.
