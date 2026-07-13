# PUSH-SWAP

This project challenges you to sort data on a stack, using a limited set of instructions, and aiming for the lowest possible number of actions. It features two core programs: `push-swap` (the brain/algorithm- basically the one that does the sorting) and `checker` (the validator-confirms if the sorting was done).

---

## Project Overview

The goal is simple- be able to sort a stack of integers in ascending order using two stacks: stack a and b. This looks like you have stack a that contains the int values received and an empty stack b which helps in sorting by following a set of intstructions. The program should display the smallest list of instructions possible.

1. `push-swap`: Receives a list of integers, calculates the shortest sequence of instructions to sort them, and prints the instructions to `stdout`.
2. `checker`: Receives a list of integers and reads stack instructions from `stdin`. It executes those instructions and prints `OK` if the stack gets correctly sorted and stack `b` is empty, or `KO` otherwise.

---

## The Instruction Set

| Instruction | Action |
| :--- | :--- |
| **`pa`** | **Push A**: Take the first element at the top of `b` and put it at the top of `a`. |
| **`pb`** | **Push B**: Take the first element at the top of `a` and put it at the top of `b`. |
| **`sa`** | **Swap A**: Swap the first 2 elements at the top of stack `a`. |
| **`sb`** | **Swap B**: Swap the first 2 elements at the top of stack `b`. |
| **`ss`** | `sa` and `sb` at the same time. |
| **`ra`** | **Rotate A**: Shift up all elements of stack `a` by 1. The first element becomes the last. |
| **`rb`** | **Rotate B**: Shift up all elements of stack `b` by 1. The first element becomes the last. |
| **`rr`** | `ra` and `rb` at the same time. |
| **`rra`**| **Reverse Rotate A**: Shift down all elements of stack `a` by 1. The last element becomes the first. |
| **`rrb`**| **Reverse Rotate B**: Shift down all elements of stack `b` by 1. The last element becomes the first. |
| **`rrr`**| `rra` and `rrb` at the same time. |

---

## Getting Started

### Prerequisites
* Go (1.18 or higher recommended)

### Installation & Compilation
Clone the repository and build the executables using the following commands:

```bash
# Clone the repository
git clone https://learn.zone01kisumu.ke/git/tabdalla/PUSH-SWAP.git
cd push-swap

# Build the binaries
go build -o push-swap cmd/push-swap/main.go
go build -o checker cmd/checker/main.go

```

---

## Usage Examples

### 1. Running `push-swap`

Pass a formatted list of integers. It outputs the minimal operations required to sort them.

```bash
$ ./push-swap "2 1 3 6 5 8"
pb
pb
ra
sa
rrr
pa
pa

```

### 2. Running `checker`

Provide the same integer configuration, then pipe or type instructions manually.

```bash
$ ./checker "3 2 1 0"
sa
rra
pb
# (Press Ctrl+D to EOF if typing manually)
KO

```

### 3. Piping them Together

The most common way to verify your sorting algorithm is working perfectly:

```bash
$ echo -e "rra\npb\nsa\nrra\npa" | ./checker "3 2 1 0"
OK

# Dynamic pipeline testing:
$ ./push-swap "5 2 3 1 4" | ./checker "5 2 3 1 4"
OK

```

---

## Error Handling

Both programs strictly handle improper inputs. If non-integers are passed, numbers overflow, duplicates are found, or an unknown command is passed to `checker`, it outputs `Error` to `stderr`.

```bash
$ ./push-swap "0 one 2 3"
Error

$ echo -e "rra\npb\nsa\n" | ./checker "3 2 one 0"
Error

```

*Note: If no arguments are passed, both programs will exit silently without displaying anything.*

---

## Testing

This project includes unit tests to verify stack operations and validate sorting edge cases. Run the tests using:

```bash
go test ./... -v

```

```

```
