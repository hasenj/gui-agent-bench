# App Spec 2: `splittrip` — Offline Group Expense Splitter

Build a native desktop application named **`splittrip`** for tracking shared trip expenses among friends and calculating the minimum bank transfers to settle up — completely offline with local JSON persistence.

## Functional Requirements
1. **Seeded Sample Trip & Local Persistence:**
   - Start with a realistic seeded weekend trip ("Kyoto Weekend", 4 people: `Ken`, `Yuki`, `Maya`, `Alex`, and 6 realistic expenses in `JPY`) when no save file exists yet.
   - Automatically persist changes to a local JSON file (plus a **Reset Sample** button).
2. **Participants Management:**
   - View all trip participants, add a new participant (with validation against empty/duplicate names), and remove a participant who has no expenses.
3. **Add / Edit / Delete Expenses:**
   - Clean form/modal to add an expense: description, numeric amount (with validation), category (`Food`, `Transit`, `Lodging`, `Tickets`, `Other`), payer dropdown, and **split mode** (`Equal split` across selected members OR `Custom shares/amounts` with live remainder check).
   - List all expenses in a clean scrollable list/table with filter by category or payer, plus delete action.
4. **Live Balance Visualization & Settlement Plan:**
   - Show each person's **total paid**, **fair share**, and **net balance** with a clean visual **positive/negative horizontal balance bar** (green for owed, red/amber for owes).
   - Compute and display the **minimum number of transfers** needed to settle all debts (e.g., `Alex → Ken: ¥6,200`).
   - Provide a **Copy Settlement Summary** button that copies a clean plain-text breakdown to the system clipboard (with visual confirmation).
5. **Visual Polish & Theme:**
   - Warm, readable personal-software aesthetic (tabular numerals for currency amounts, crisp hierarchy).
   - **Light / Dark mode toggle** in the header/toolbar.
6. **Build & Verification:**
   - Must compile cleanly into a native macOS desktop app/binary.
   - Capture light & dark screenshots if supported and verify add-expense + settlement math cleanly.
