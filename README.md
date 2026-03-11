### 🚀 GO-RELOADED: TEXT COMPLETION TOOL
### ✍️ AUTHOR

### Name: ESTHER

### Role: Aspiring Developer

### Project: Go-Reloaded (Automated Text Formatter)

## 🛠️ STEP 1: TOKENIZATION

The first step of the program is to read the input file and convert the raw string into a Slice of Strings using strings.Fields.

    The Goal: To strip away all irregular whitespace, tabs, and newlines so the program can process individual "tokens" (words and commands) with 100% accuracy.

## ⚙️ STEP 2: DYNAMIC COMMAND PROCESSING

The handleCommands function is the "engine." It iterates through the slice and looks for specific tags.

    Numerical Bases: Converts (hex) and (bin) numbers into Decimal using the strconv package.

    Case Modifiers: Applies ToUpper, ToLower, or Title (Capitalize) logic based on (up), (low), or (cap).

    Multi-word Support: Handles tags like (up, 2) by using a nested loop to modify the specific number of previous words.

    Cleanup: Every time a command is executed, the tag itself is deleted from the slice to keep the final output clean.

## 📐 STEP 3: PUNCTUATION ALIGNMENT

The program uses Regular Expressions (Regex) to ensure the text follows standard English typesetting rules.

    Punctuation "Hugging": Marks like , . ! ? : ; are pulled to the left to touch the preceding word.

    Space Correction: The logic ensures exactly one space follows every punctuation mark unless it is at the very end of the sentence.

## 🧲 STEP 4: APOSTROPHE STATE MACHINE

Since opening and closing single quotes (') look identical, the program uses a Boolean State Machine to track the "state" of the quote.

    State: Opening — The quote is prefixed to the following word.

    State: Closing — The quote is suffixed to the previous word.

    This ensures that ' hello ' transforms into 'hello' without any manual counting errors.

## 🍎 STEP 5: FINAL GRAMMAR PASS (A VS AN)

The final polish is the a/an correction. This runs after the quotes are attached to ensure accuracy.

    The program "looks through" any starting punctuation or quotes using strings.TrimLeft.

    If the word starts with a vowel (a, e, i, o, u) or a silent h, the article is automatically converted to an.

## 💻 USAGE INSTRUCTIONS

    Run the tool:
    Bash

    go run . sample.txt result.txt

    Verify the results:
    Compare result.txt against the project requirements to ensure all transformations were successful.