# DECISIONS.md

## 1. Map in Library vs slice in BankAccount
Library in library/library.go stores books in map[string]Book because lookups, duplicate checks, and updates by book ID need O(1) access without scanning the collection. BankAccount in bank/bank.go stores entries in transactions []string because transaction history is an append-only ordered log where chronological order matters. Swapping them would hurt: a slice for Library would make duplicate and borrow checks slower, while a map for BankAccount would lose natural operation order and require synthetic keys.

## 2. Pointer receivers
AddBook, BorrowBook, and ReturnBook on *Library (and Deposit and Withdraw on *BankAccount) use pointer receivers because they mutate internal state (books map, IsBorrowed flag, Balance, and transactions slice). With a value receiver on BankAccount, Deposit or Withdraw would modify a copy of the struct, leaving the caller's balance and slice unchanged. I verified the mutation behavior during the interactive menu run where deposits, withdrawals, and borrow/return states persisted across prompts.

## 3. Polymorphism in Company
Company in company/company.go stores map[uint64]Employee and ListEmployees() iterates over the values calling e.GetDetails(). Because both FullTimeEmployee and PartTimeEmployee implement GetDetails() string, Go dispatches to the concrete method through the interface value without type switches. In my run, this printed both FullTime #1 Amina (salary: 2500.00) and PartTime #2 Daniyar (rate: 20.00, hours: 60.0).

## 4. Change request: preserve insertion order for available books
To return available books from Library in the order they were added, I would keep books map[string]Book for O(1) lookup by ID and add an order []string slice of IDs on Library (updated in AddBook). ListAvailableBooks() would then iterate over order and look up each book in books, skipping any with IsBorrowed == true. That preserves fast ID checks while making listing deterministic.

## 5. Checkpoint (self-check)
Because I missed the practice session due to illness, I ran a self-check in PowerShell (gofmt -w ., go vet ./..., go run .) covering all four menu items. Library rejected duplicate B1 and missing B7, Shapes printed 6.00 area and 12.00 perimeter for the 3-4-5 triangle, and Bank rejected 0 deposit and 1500 withdrawal while keeping only successful transactions. After checking the git log, I also plan to verify library/library.go commit content and add the documentation files in a follow-up commit.