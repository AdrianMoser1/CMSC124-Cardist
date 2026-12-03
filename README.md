
# Cardist

## Creators

- Adrian Moser (AdrianMoser1)
- Lunele Moscos (LuneleIven)

## Overview

Cardist is a small, dynamically typed scripting language for describing turn-based card game rules, cards, effects, costs, and turn sequencing. It's built for someone designing a card game who wants to write "what a card does" as readable code with corresponding syntax rather than a giant switch statement in a general-purpose language. It simplifies the core idea of PVE card game building: it shouldn't be too complicated to make one, especially for aspiring game designers.

## Host language and build

- Host language: Go (version pinned in `go.mod`, currently 1.27.0)
- Version metadata: go.mod
- Build: `./build.sh`
A fresh clone needs the Go version in `go.mod` (or newer) on PATH. `./build.sh` and `./run` require Bash. On Windows, run them from Git Bash.

## Running it

| Command | What it does |
|---|---|
| `./run <file>` | Executes a script. Only explicit print statements produce output. |
| `./run --tokenize <file>` | Scans the file and prints its token stream. |
| `./run --parse <file>` | Scans and parses the file, then prints its AST, one expression per line, in parenthesized prefix form. |
| `./run --parse-script <file>` | Parses a full script and prints one parenthesized tree per top-level declaration or statement. |
| `./run --eval <file>` | Scans, parses and evaluates the file, printing the value of each expression, one per line. |
| `./run --trace-combat <file>` | Executes a script and explains combat actions on stderr. `print` still writes to stdout. |
| `./run --battle-report <file>` | Executes a script and writes one JSON battle report on success. |
| `./run` | Starts the REPL. One evaluator for the whole session, so variables persist. A line ending in `;` or `}` runs as statements, and a bare expression prints its value. A bad line prints its error on stderr and returns the prompt. |

| Exit code | Meaning |
|---|---|
| 0 | clean run (token stream or AST printed, or program ran to completion) |
| 64 | invalid command-line usage |
| 65 | scanner or parser rejected the input (unterminated string, illegal character, or syntax error) |
| 66 | file could not be read/opened |
| 70 | the file parsed, evaluation started, and a runtime error stopped it (e.g. `"a" - 1`, `1 / 0`) |
| 74 | the battle report could not be written |

### Showcase

Run `./run examples/enemy_ai.crd` after building. The fight cycles through enemy moves with a closure, chooses the player's response, and uses recursion to estimate remaining poison damage.

## File extension

`.crd` — must match the `ext` field in `tests/lab*/manifest.json`. Lab 0 is the exception and uses `.src`.

## Lexical structure
### Token list

Every token type the scanner can emit, listed once. Names are the `TOKEN_` constants in `scanner/scanner.go` minus the prefix.

| Category | Token types | Why it earns its place |
|---|---|---|
| Grouping | `LEFT_PAREN` `RIGHT_PAREN` | expression grouping and call arguments |
| Blocks | `LEFT_BRACE` `RIGHT_BRACE` | block delimiters; braces do the scoping since whitespace is not significant |
| Arithmetic | `PLUS` `MINUS` `STAR` `SLASH` | the four arithmetic operators |
| Comparison / logic | `BANG` `BANG_EQUAL` `EQUAL_EQUAL` `GREATER` `GREATER_EQUAL` `LESSER` `LESSER_EQUAL` | comparisons and logical negation |
| Assignment | `EQUAL` | assignment, and `var x = 1;` style declarations |
| Punctuation | `COMMA` `COLON` `SEMI_COLON` | `COMMA` for argument/parameter lists, `COLON` for switch labels, and `SEMI_COLON` terminates simple statements |
| Literals | `IDENTIFIER` `STRING` `NUMBER` | names, text, and numbers |
| General keywords | `VAR` `IF` `ELSE` `ELSEIF` `SWITCH` `CASE` `DEFAULT` `WHILE` `FOR` `BREAK` `CONTINUE` `FUNC` `RETURN` `PRINT` `TRUE` `FALSE` `NIL` `AND` `OR` | general-purpose control flow and values |
| Domain keywords | `CARD` `ENERGY` `COST` `ENEMY` `INTENT` `ARTIFACT` `ELIXIR` `DEAL` `BLOCK` `APPLY` `DRAW` `BANISH` `TURN` `PLAYER` `EFFECT` | combat vocabulary (see design rationale) |
| End | `EOF` | tells the parser where the input stops |

### Keywords

All 34 keywords tokenize and have a role in the parser or evaluator. No keywords are scanner-only.

| Keyword | Purpose |
|---|---|
| var | declares a variable |
| if | conditional branch |
| elseif | adds an alternate branch with its own condition |
| else | last alternate branch |
| switch | selects a branch by matching a value |
| case | labels a branch with an expression to match |
| default | labels the fallback branch |
| while | loop |
| true | boolean literal |
| false | boolean literal |
| nil | absence of a value |
| and | logical AND |
| or | logical OR |
| func | identify to be a function that can be called |
| print | prints for user view |
| return | return a value when from function |
| for | looping with optional initializer, condition and increment |
| break | exits the nearest loop or switch |
| continue | advances the nearest loop to its next iteration |
| card | defines a card by name |
| energy | sets energy in a player definition or reads current turn energy with `energy()` |
| cost | sets a card's cost or reads it with `cost(card)` |
| enemy | names the enemy combatant or starts an enemy definition |
| intent | defines the enemy's end-of-turn action |
| artifact | defines an item whose effect runs at the start of the player's turn when owned by the player |
| elixir | defines an item with consumable charges |
| deal | deals damage through `deal(target, n)` |
| block | adds block through `block(target, n)` |
| apply | adds status stacks through `apply(target, name, n)` |
| draw | moves cards from draw pile to hand through `draw(target, n)` |
| banish | removes a card from hand through `banish(target, card)` |
| turn | runs a turn body with energy and combat hooks |
| player | names the player combatant or starts a player definition |
| effect | defines a named status or the effect of a card, artifact or elixir |

### Operators

| Operator | Category | Operands | Associativity | Precedence |
|---|---|---|---|---|
| `=` | assignment | binary | right | 1 |
| `or` | logical | binary | left | 2 |
| `and` | logical | binary | left | 3 |
| `==`, `!=` | comparison | binary | left | 4 |
| `<`, `<=`, `>`, `>=` | comparison | binary | left | 5 |
| `+`, `-` | arithmetic | binary | left | 6 |
| `*`, `/` | arithmetic | binary | left | 7 |
| `!` | logical negation | unary | right | 8 |
| `-` | arithmetic negation | unary | right | 8 |

`=` is now parsed. It is right-associative, and the target is validated after the left side is parsed.

### Punctuation

| Character | Token | Use |
|---|---|---|
| `(` `)` | LEFT_PAREN, RIGHT_PAREN | grouping |
| `{` `}` | LEFT_BRACE, RIGHT_BRACE | blocks |
| `,` | COMMA | separator in lists |
| `:` | COLON | ends a `case` or `default` label |
| `;` | SEMI_COLON | required after simple statements in scripts and optional in --parse and --eval |

### Literals

| Kind | Syntax | Produces |
|---|---|---|
| number | `6`, `1.5` | Go float64 |
| string | `"Strike"`, `"Deals ${damage} damage"`, single source line | Go string |
| boolean | `true`, `false` | Go bool |
| nil | `nil` | Go nil interface |

- Numbers: digits, optionally `.` followed by at least one digit. `.5` is not a number (the `.` is an illegal character) and `5.` scans as `5` followed by an illegal `.`.
- Strings: must close on the same line. A newline before the closing quote is an `Unterminated string.` error. The lexeme keeps the quotes; the literal does not.
- Strings accept `\"`, `\\`, `\n`, `\t`, and `\$`. `${name}` looks up a binding in the current scope when the literal runs and formats its value like `str`. An undefined name is a runtime error. Write `\${name}` to keep a placeholder literal.

### Identifiers

- Start characters: ASCII letters (`A`–`Z`, `a`–`z`), `_`
- Continue characters: ASCII letters, ASCII digits (`0`–`9`), `_`
- Case-sensitive: yes
- No reserved-word prefixing restriction — `energy_gained` and `intent_next`
  scan as identifiers, not as keyword-plus-suffix.

### Comments

- Line comments: `//`
- Block comments: not supported
- Nesting: not applicable
- Harness note: `comment_prefix` in `tests/lab1/manifest.json` is set
  to `//`.

## Whitespace and termination

- Whitespace significant: no, beyond separating tokens
- Expression separation: the parser consumes a complete expression, optionally consumes one `;`, then starts the next expression. Newlines are whitespace, not separators. Use `;` between expressions to make boundaries explicit; `1 -2` is one subtraction expression, while `1; -2;` is two expressions.
- Statement terminator: `;` is optional in `--parse` and `--eval`. Statement mode requires `;` after a variable declaration, `print`, `return`, `break`, `continue`, or an expression statement. The `hp`, `energy` and `cost` fields in combat definitions also end in `;`.
- Block delimiters: braces `{ }`
- Grouping delimiters: parentheses `( )`

## Token output format
```
Token(type=CARD, lexeme=card, literal=null, line=1)
```
Fields, in order: token type, the raw source text, the literal value (`null` for non-literal tokens), and the 1-indexed source line. String lexemes include their quotes and their literals do not; number literals print as Go prints a float64 (`1`, `1.5`).

## Parse output format

`--parse` prints one line per top-level expression, in prefix parenthesized form. The operator comes before its operands, so the tree's structure is readable without recognizing Cardist's precedence rules:

```
(+ 2.0 (* 3.0 4.0))
```

- A parenthesized group in the source becomes `(group <inner>)` in the output, since the printed tree has no parentheses of its own to reuse.
- Numbers always print with a decimal point, even whole ones: `6` prints as `6.0`.
- Strings and identifiers print as their own bare text, with no surrounding quotes.
- An expression-mode file is parsed into one `Program` AST root containing its expressions in source order; the printer emits one line per child expression. See Whitespace and termination for boundaries.
- A semicolon can separate expressions in expression mode. See Whitespace and termination.
- A rejected file prints nothing to stdout — diagnostics go to stderr only, per Errors and diagnostics.

## Errors and diagnostics
Message format (on stderr):
```
[line 4] Error: Unterminated string.
[line 9] Error: Unexpected character '$'.
```
Scanning continues after an error so several problems are reported in one pass. A multi-byte character (for example `©`) is reported once, as itself.

| Failure | Exit code |
|---|---|
| lexical error (unterminated string, illegal character) | 65 |
| syntax error | 65 (Lab 2) |
| runtime error | 70 (Lab 3) |

Runtime errors print on stderr in the form `[line 3] Runtime error: Operands must be numbers.` Evaluation stops at the first one. Output printed before it stays on stdout.

### Error recovery

When a syntax error interrupts a statement, the parser calls `synchronize()` to find where the next statement can start, then keeps parsing. Recovery is best effort and may skip some syntax errors. The token-skipping steps below apply when recovery starts before EOF and away from an open block's closing `}`. Recovery can also stop at a brace or EOF.

- `synchronize()` always consumes at least one token first. A bad token can never be read twice, so recovery cannot loop forever or hit the harness 15-second limit.
- It then drops tokens until it has just passed a `;`, or the next token is a statement-start keyword (`var`, `print`, `if`, `while`, `for`, `return`, `func`, and the other keywords listed in `synchronize()`).
- Errors print to stderr as found. If there was any, the script exits 65 and nothing runs, so stdout stays empty.
## Grammar

Cardist's script and expression grammar, in the textbook's `*`/`?`/`|` shorthand. Terminals are quoted; non-terminals aren't. The expression rules are ordered from lowest precedence (`assignment`) to highest (`primary`); each delegates to a tighter rule, which is what makes precedence a consequence of call order rather than a checked table.

```
script      → declaration* EOF
declaration → funDecl | varDecl | enemyDecl | statement
funDecl     → "func" IDENTIFIER "(" parameters? ")" block
parameters  → IDENTIFIER ( "," IDENTIFIER )*
varDecl     → "var" IDENTIFIER ( "=" expression )? ";"
statement   → ifStmt | whileStmt | forStmt | switchStmt | breakStmt | continueStmt
            | printStmt | returnStmt | block | exprStmt | turnStmt
            | playerDecl | enemyDecl | cardDecl | statusDecl | artifactDecl | elixirDecl
returnStmt  → "return" expression? ";"
ifStmt      → "if" ifTail
ifTail      → "(" expression ")" statement ( "elseif" ifTail | "else" statement )?
whileStmt   → "while" "(" expression ")" statement
forStmt     → "for" "(" ( varDecl | exprStmt | ";" )
              expression? ";" expression? ")" statement
switchStmt  → "switch" "(" expression ")" "{" caseArm* ( defaultArm caseArm* )? "}"
caseArm     → "case" expression ":" declaration*
defaultArm  → "default" ":" declaration*
breakStmt   → "break" ";"
continueStmt → "continue" ";"
block       → "{" declaration* "}"
printStmt   → "print" expression ";"
exprStmt    → expression ";"
turnStmt    → "turn" block
playerDecl  → "player" "{" ( "hp" "="? expression ";" | "energy" "="? expression ";" )* "}"
enemyDecl   → "enemy" ( STRING | IDENTIFIER ) "{" ( "hp" "="? expression ";" | "intent" block )* "}"
cardDecl    → "card" STRING "{" ( "cost" "="? expression ";" | effectField )* "}"
            | "card" IDENTIFIER "{" ( "cost" "="? expression ";" | "effect" block )* "}"
effectField → "effect" "(" parameters? ")" block
statusDecl  → "effect" STRING "(" parameters ")" block
artifactDecl → "artifact" STRING "{" effectField "}"
elixirDecl  → "elixir" STRING "{" effectField "}"

program     → ( expression ";"? )* EOF      // --parse, --eval and expression-mode REPL input

expression  → assignment
assignment  → or ( "=" assignment )?
or          → and ( "or" and )*
and         → equality ( "and" equality )*
equality    → comparison ( ( "!=" | "==" ) comparison )*
comparison  → term ( ( ">" | ">=" | "<" | "<=" ) term )*
term        → factor ( ( "-" | "+" ) factor )*
factor      → unary ( ( "/" | "*" ) unary )*
unary       → ( "!" | "-" ) unary | call
call        → primary ( "(" arguments? ")" )*
arguments   → expression ( "," expression )*
primary     → NUMBER | STRING | name
            | "true" | "false" | "nil"
            | "(" expression ")"
name        → IDENTIFIER | "player" | "enemy" | "deal" | "block" | "draw"
            | "energy" | "cost" | "banish" | "apply"
```
Plain file execution and `--parse-script` use the script grammar. Variable declarations, print, return and expression statements require semicolons.
print evaluates an expression and prints its value. An expression
statement evaluates its expression and discards the result.

The existing expression-program grammar remains in use for --parse
and --eval, preserving the earlier labs' behavior.

- `or` and `and` are Cardist's own precedence levels, sitting above `equality`, matching the keyword operators in the Operators table.
- `and`/`or` are word tokens (`TOKEN_AND`, `TOKEN_OR`), not symbols — the grammar quotes them as literals the same way it quotes `"+"`, since they're still terminals from the parser's point of view.
- `primary` accepts a bare `IDENTIFIER` as a variable reference. In a script it reads the binding; a name with no binding is a runtime error (exit 70).
- Conditional branches evaluate truthiness with the same rule as Lab 3: only `false` and `nil` are falsey. A `0`, an empty string, and a nonempty string all count as truthy.
- `if` has an optional `else`; `elseif` is a single keyword that produces the same nested `if` as `else if`, and the `else` always binds to the nearest matching `if` (the dangling-else rule).
- A `{ }` body gets a fresh scope each pass, so a `var` inside it is gone after the loop.
- Left recursion is avoided throughout: every binary rule calls its next-tighter neighbor before it can loop, and `unary`'s self-reference always consumes a `!` or `-` first.
- Repetition is imperative: `while` re-checks its condition before every pass
  and runs the body only while it is truthy (only `false` and `nil` are falsey).
- `for` is desugared in the parser (`parser/for_stmt.go`); there is no `for` node and the evaluator has no `for` case:
  `for (init; cond; incr) body` becomes `{ init; while (cond) { body; incr; } }`.
  - Every clause is optional. An empty condition becomes `true`, so `for (;;)` can loop forever.
  - The outer block holds `init`, so a loop variable declared there is gone after the loop (`print i;` after it is `Undefined variable 'i'.` if no outer binding exists).
  - `init` is a `var` declaration, an expression statement, or just `;`.
- `switch` evaluates its subject once, then checks `case` expressions in order with the same equality as `==`. It runs the first matching arm in its own scope, with no fall-through. An optional `default` can appear anywhere and runs only if no case matches.
- `break;` exits the nearest loop or switch. `continue;` advances the nearest loop and still runs a `for` loop's increment. Inside a function or closure, the enclosing construct must be within that body.
- Combat definition fields may appear in any order, once per field. `hp` is an ordinary identifier outside the field position. `player {` and `enemy "Name"` start definitions, while `player` and `enemy` can also be used as expressions.
- `and` and `or` parse as ordinary `BinaryExpr` nodes. The short-circuit happens in the evaluator, which skips the right operand when the left already decides. `or` sits below `and`, so `a or b and c` is `a or (b and c)`.
- `func` declares a named function. It is a declaration like `var`, and its
  name is an ordinary variable holding the function, so functions can be
  stored, reassigned and printed (`<fn name>`).
- A call is postfix on any expression, so `f()()` and `(f)()` parse.
  Calling a non-function is a runtime error (`Can only call functions.`), and
  so is a wrong argument count (`Expected N arguments but got M.`).
- A function keeps the scope it was written in (its closure). Each call
  runs in a new scope enclosing that closure, not the caller's scope. This
  is what makes Cardist lexical, and it keeps a block's variables alive after
  the block ends if a function written inside it still refers to them.
- `return expr;` ends the function and gives `expr` as the call's value; a bare
  `return;` or falling off the end gives `nil`. A return travels up through
  every enclosing loop and block until the function call catches it, so an
  early return inside nested `while`/`for`/`if` leaves all of them. Scope is
  still restored on the way out.
- `return` outside a function is a runtime error (exit 70): `Can't return from
  top-level code.` Cardist has no resolver pass, so it is caught when it runs,
  the same way undefined names are.
- Closures keep the scope they were written in, so a returned function can
  still read and change variables from the call that made it (`makeCounter`).
  Each call to the outer function makes a fresh scope, so two counters never
  share state.
- Closures made inside a `for` loop share the loop variable: `for` is one outer
  block, so there is one `i` and every closure sees its final value. To give
  each pass its own value, copy it into a `var` inside the body
  (`tests/lab5/loop_closures.crd`).

`program` accepts zero or more expressions with optional semicolons. An empty or comment-only program succeeds without output. The AST has one `Program` root; `--parse` prints each expression subtree on its own line.

`./run --parse` consumes an optional `;` after each complete expression (see Whitespace and termination).
### Declarations and assignment

- `var` is legal at the top level of a script, inside a block (including a function body), and in a `for` initializer. It is not an expression, so `print var x;` and `1 + var x;` are syntax errors.
- The assignment target is checked while parsing, not while running. The parser reads the left side as a normal expression first. If `=` follows, it accepts the left side only when it is a bare name. `1 = 2`, `a + b = c` and `(a) = 1` give `Invalid assignment target.` on stderr and exit 65, before any statement runs.

## Semantics

### Paradigm, mutability and output
- **Paradigm:** imperative and statement-based. A program is a list of
  statements run in order; values are dynamically typed.
- **Mutability:** every variable is mutable through `=`. There are no
  constants. A value's type can change too (`x = 1; x = "one";`).
- **Output:** in a script file, only `print` writes to stdout; an expression
  statement like `2 + 3;` runs and its value is thrown away. In the REPL, a
  top-level expression statement (`x + 1;`) or a bare expression (`x + 1`)
  also prints its value. Entering `2 + 3` prints `5`.

### Scope rule: static (lexical)
Cardist uses static, or lexical, scope. A name means whatever it meant
where the code is written, not whoever is running it.

How the code does it: when a block runs, `executeBlock` gets
`NewEnvironment(e.env)`, a new scope whose enclosing link is the scope the
block is written in. Lookup (`Get`) and assignment (`Assign`) walk those
links outward and use the first match. The links follow the source, so
lookup follows the source.

    var damage = 6;          // global: damage = 6
    {
        var damage = 9;      // block:  damage = 9 -> links to global
        print damage;        // 9 (found in the block, stops there)
    }
    print damage;            // 6 (block scope is gone, global is back)

Why not dynamic scope: Cardist scripts describe cards, and a card's
effect should mean what its text says no matter who plays it or when.
With dynamic scope, a name inside an effect would pick up the value from
whoever called it. The same card would deal different damage depending on
the caller, and you couldn't tell by reading the card. Lexical scope keeps
every card predictable: read the code around it and you know what each
name refers to.

Blocks alone can't show the difference between static and dynamic
scope, since every block is also run where it is written. Functions (Lab 5)
can: `tests/lab5/lexical_scope.crd` calls a function from a scope that has
its own `a`, and the function still sees the `a` from where it was
defined.

A function captures the environment where its declaration runs. Each call creates a fresh scope linked to that captured environment. Lookup starts in the call's own scope and walks the captured chain live. If an enclosing local declaration has yet to run, lookup finds the nearest existing binding farther out or raises `Undefined variable` if none exists. After the declaration runs, the same closure sees the new local binding. `tests/lab5/late_local_capture.crd` exercises both calls.

### Scope, binding and lifetime
- Assignment never creates a binding. Redeclaring in the same scope overwrites.
- Names, values and types are bound at run time; values and types can change.
- Globals last for the whole run or REPL session. Block bindings start when
  their `var` runs and stop being visible when the block exits (restored with
  `defer`, including on errors). Leaving a block only ends visibility: the Go
  map is freed later by the garbage collector, and a closure can keep it
  alive. `block_scope_ends.crd` tests the visibility half;
  `tests/lab5/closure_capture.crd` tests the storage half. A function call
  also restores the previous scope when it exits, including after a runtime
  error in the REPL.
- `var x;` is `nil`. Undefined names are runtime errors (exit 70), which keeps
  Lab 5 recursion working without a resolver pass.
- The REPL shares one evaluator; a top-level `expr;` or a bare `expr` prints.
### Evaluation model
The parser builds one tree per file. In expression mode, the root's children are the file's expressions in source order, and operand-bearing nodes (`UnaryExpr`, `BinaryExpr`, `GroupingExpr`) hold their operands as child nodes. Two visitors walk that same tree: `AstPrinter` (`--parse`) and `Evaluator` (`--eval` and the REPL). The evaluator is a post-order traversal: each node evaluates its children first, then does its own work, so `*` in `2 + 3 * 4` is computed before `+`. `and` / `or` are the exception, because they skip the right child when the left already decides the result. The root is `Program` in expression mode and `Script` in script mode.

An expression's runtime error is raised as a `RuntimeError` carrying the relevant token (for the line number) and caught by `Evaluator.Evaluate`. Turn execution also catches errors raised by combat hooks. The REPL prints the error and continues; `--eval` prints it and exits 70.

### Value representation
Every runtime value is Go's `any`, holding exactly one of `float64`, `string`, `bool`, `nil`, or a reference to a user-defined function, native function, combatant or card. This is the uniform storage the evaluator returns. Go type switches (`v.(type)`) and type assertions are the runtime interrogation (`+` uses type assertions to choose between adding and concatenating). Arithmetic converts back out with a type assertion (`v.(float64)`). Go's `any` is the idiomatic answer here: it is Go's own uniform-storage type, so we don't need a hand-rolled tagged struct.

### Evaluation order
Left to right, always. For an ordinary binary expression the left operand is fully evaluated, then the right, and only then are the operand types checked. Operands are evaluated before type checks, so the checks run on values, never on the tree. With functions that have side effects, this order is observable.

### Values and traversal

Runtime values use Go `any`: numbers are `float64`, strings are `string`, booleans are `bool`, and `nil` represents absence. Function values hold references to user-defined or native functions. Combatant and card values also hold references. `Expr.Accept` and visitor methods return `any` so the AST printer can return text while the evaluator returns runtime values. Operators retain their scanner token, including `Line`, for diagnostics.

The evaluator walks each expression AST recursively. Literals return their value; grouping returns its inner value. Unary operators evaluate their operand first. Ordinary binary operators evaluate the left operand, then the right, then apply the operator. Program expressions run in source order.

### Operators and type checks

| Operators | Behavior |
|---|---|
| `+` | Adds two numbers or concatenates two strings. Mixed types are errors; no implicit conversion. |
| `-`, `*`, `/` | Require two numbers. Division by zero is a runtime error. |
| Unary `-` | Requires a number and negates it. |
| `<`, `<=`, `>`, `>=` | Require two numbers and return a boolean. |
| `==`, `!=` | Compare values of matching types; unlike types are unequal. `nil == nil` is true. Strings compare by content. Functions, combatants and cards compare by identity. |
| `!` | Negates the operand's truthiness. |
| `and` | Returns the left operand if falsey; otherwise evaluates and returns the right operand. |
| `or` | Returns the left operand if truthy; otherwise evaluates and returns the right operand. |

Only `false` and `nil` are falsey. Everything else, including `0` and `""`, is truthy. `and` and `or` short-circuit and return an operand, not necessarily a boolean: `true or 1 / 0` returns `true` without a division error.

### Value printing
| Value | Prints as | Example |
|---|---|---|
| number | shortest exact form, no trailing `.0` | `5.0` -> `5`, `3.5` -> `3.5` |
| string | the raw text, no quotes | `"hi"` -> `hi` |
| boolean | `true` / `false` | |
| nil | `nil` | |
| native function | `<native fn>` | `print clock;` |
| combatant | `<name hp=N block=N>` | `<enemy hp=0 block=0>` |
| card | `<card name cost=N>` | `<card Strike cost=1>` |

One function, `FormatValue` in `evaluator/printer.go`, is used by both `--eval` and the REPL, so the two cannot disagree. `--parse` is unchanged and still prints numbers with a decimal point (`6.0`), because it prints tree nodes, not computed values.

### Native functions

Natives are Go code behind the same `Callable` interface user functions use, so `VisitCall` checks arity and "not callable" once for both. They are defined in the global environment before any user code runs, and they are ordinary values: `var c = clock;` works, and so does passing `str` as an argument.

| Name | Arity | Returns | Notes |
|---|---|---|---|
| `clock()` | 0 | number | Wall-clock time in seconds. Compare two readings; never expect an exact value. |
| `str(x)` | 1 | string | Any value formatted exactly as `print` shows it: `str(5)` is `"5"`, `str(nil)` is `"nil"`. |
| `setCallDepthLimit(n)` | 1 | number | Set the active call limit and return its previous value. Accepts whole numbers from 1 to 10000. |
| `deal(target, n)` | 2 | number | Block soaks damage first, then HP drops (never below 0). Returns the HP actually lost. |
| `block(target, n)` | 2 | number | Adds block. Returns the block now held. |
| `draw(target, n)` | 2 | number | Moves up to `n` cards from the draw pile to the hand. Returns how many moved. |
| `deck(owner, name, n)` | 3 | number | Adds `n` copies of a named card to the owner's draw pile. Returns how many were added. |
| `create(owner, name, n)` | 3 | number | Adds `n` copies of a named card directly to the owner's hand. Returns how many were added. |
| `play(owner, card, target)` | 3 | boolean | During a turn, spends the card's cost, removes it from the owner's hand and runs its effect on the target. Returns `false` if the card is absent from that hand or energy is insufficient. |
| `hand(target, i)` | 2 | card or `nil` | Reads the card at zero-based hand index `i`, or returns `nil` if the index is out of range. |
| `cost(card)` | 1 | number | Returns the card's energy cost. |
| `banish(target, card)` | 2 | boolean | Removes that copy from the target's hand. Returns `true` if it was present. |
| `energy()` | 0 | number | Returns remaining energy during the current turn. |
| `spend(n)` | 1 | boolean | Spends `n` energy during the current turn. Returns `false` if energy is insufficient. |
| `apply(target, name, n)` | 3 | number | Adds `n` stacks of a named status and returns the resulting stack count. |
| `stacks(target, name)` | 2 | number | Returns the count of a named status, or 0 if the target has no stacks of it. |
| `obtain(owner, name)` | 2 | boolean | Gives the owner an artifact or one elixir charge. Returns `false` for an artifact the owner already has. |
| `use(owner, name, target)` | 3 | boolean | Consumes one elixir charge and runs its effect on the target. Returns `false` if the owner has no charge. |
| `addCard(owner, card)` | 2 | card | Appends a distinct copy of a card value to the draw pile and returns it. |
| `summon(definition)` | 1 | entity | Loads an identified enemy template into the live enemy slot. |
| `runIntent(actor, target)` | 2 | any | Runs the actor's intent explicitly and returns its result. |
| `saveCombat(name)` | 1 | nil | Saves or replaces a named combat checkpoint. |
| `restoreCombat(name)` | 1 | nil | Restores a named combat checkpoint. |

`target` and `owner` take the `player` or `enemy` combatant value. Combat amounts `n` and hand indices must be whole numbers, zero or more. `deal`, `block`, `draw`, `energy`, `cost`, `banish`, `apply`, `player` and `enemy` stay reserved words; the parser accepts them as names in expressions.

In script files, output stays the `print` statement. No native writes to stdout, so `print str(5) + " hp";` prints `5 hp`. A wrong argument count is the usual runtime error, for example `Expected 0 arguments but got 1.` for `clock(1)`.

### Combat

Each script has one player and one enemy, available as `player` and `enemy`. Both start with empty hands and draw piles. The player starts with 80 HP and 3 energy per turn. Use `player { hp 30; energy 2; }` to set those values. Omitted fields use the defaults, so `player {}` sets both back to their defaults. The enemy starts with 0 HP. An `enemy "Name" { ... }` definition sets its name, HP and intent, and clears its block, statuses, artifacts and elixir charges. Omitted enemy HP defaults to 0. The `hp`, `energy` and `cost` expressions run when their definitions execute and must produce whole numbers, zero or more.

`card "Name" { ... }` registers a card by name. Cost defaults to 0 and a card without an effect can still be played. `deck(player, "Name", n)` adds distinct copies to the draw pile, and `create(player, "Name", n)` adds them straight to the hand for token cards. `play(player, card, target)` works only during a turn and removes the card from the hand when played. A card, artifact or elixir's `effect` block receives one argument. For example, `effect()` parses, but playing a card with that effect raises `Expected 0 arguments but got 1.` Effect and intent bodies capture their defining scope like functions.

`effect "Name" (target, stacks) { ... }` defines a status. `apply(target, "Name", n)` adds stacks, and `stacks(target, "Name")` reads their count. Both require a defined status name. Each status tick receives the combatant and its current stack count, then removes one stack after the effect runs. A status expires at zero. A new status applied during a tick becomes eligible on the following turn.

`artifact "Name" { effect(owner) { ... } }` defines a reusable item. `elixir "Name" { effect(target) { ... } }` defines a consumable. `obtain` grants an artifact once per owner or adds one elixir charge per call. `use` spends a charge and works outside turns too. Using an artifact with `use` or passing an unknown item name is a runtime error. Artifact and elixir names cannot overlap.

`turn { ... }` sets the player's energy, runs the player's artifacts in obtain order, then runs the body in a fresh scope. On normal completion or a `return`, `break` or `continue` out of the body, the end hooks run in order.

1. Clear enemy block.
2. Run the enemy's `intent` if one is defined and the enemy has positive HP.
3. Tick statuses on the player, then on the enemy, in application order for each combatant.
4. Clear player block.

Energy is available during both sets of hooks. Enemy block gained during intent can soak status damage and carry into the next turn. A runtime error aborts the remaining turn work, so an error in an artifact or the body skips the end hooks. Turns cannot nest, including inside hooks.

#### Worked example

Save this as `combat.crd` and run `./run combat.crd`. The Cultist alternates between attacking and blocking. Ignite creates the Spark token directly in the player's hand.

```
player { hp 30; energy 2; }

card "Spark" { cost 0; effect(target) { deal(target, 3); } }
card "Ignite" {
    cost 1;
    effect(target) { deal(target, 2); create(player, "Spark", 1); }
}
card "Venom" { cost 1; effect(target) { apply(target, "Poison", 2); } }
effect "Poison" (target, stacks) { deal(target, stacks); }
artifact "Anchor" { effect(owner) { block(owner, 3); } }
elixir "Fire Potion" { effect(target) { deal(target, 4); } }

{
    var attack = true;
    enemy "Cultist" {
        hp 40;
        intent {
            if (attack) deal(player, 5);
            else block(enemy, 4);
            attack = !attack;
        }
    }
}

deck(player, "Ignite", 1);
deck(player, "Venom", 1);
obtain(player, "Anchor");
obtain(player, "Fire Potion");

turn {
    draw(player, 2);
    play(player, hand(player, 0), enemy); // Ignite, leaving Venom then Spark
    play(player, hand(player, 1), enemy); // Spark
    play(player, hand(player, 0), enemy); // Venom
}
print player;
print enemy;
print stacks(enemy, "Poison");

turn { use(player, "Fire Potion", enemy); }
print player;
print enemy;
print stacks(enemy, "Poison");
```

```
<player hp=28 block=0>
<Cultist hp=33 block=0>
1
<player hp=28 block=0>
<Cultist hp=29 block=3>
0
```

### Combat definitions and reports

Identifier declarations such as `card Jab { cost = 1; effect { deal(target, 6); } }` bind reusable definitions in lexical scope. Use `addCard(player, Jab)` to add a copy to the player's deck. An identifier enemy declaration makes a template. Use `summon(Guard)` to load it, then `runIntent(enemy, player)` to run its intent. Identifier bodies receive `actor` and `target`. Quoted enemy definitions configure the live enemy immediately and run their intent automatically at turn end.

Save and restore checkpoints inside turns or outside turns. Restore in the same kind of context as the save. A checkpoint preserves combatant references and card identities while restoring stats, piles, intents, statuses, items, and active turn energy. Script bindings, definitions and the event history continue from the current run.

Launch `./run --trace-combat examples/authored_duel.crd` to see damage, block absorption, draws, energy changes and checkpoint restores. `./run --battle-report examples/authored_duel.crd` produces JSON with `turns`, `winner`, `player`, `enemy`, `events` and `output`. The summary follows the built-in combatants. Winner values are `player`, `enemy`, `draw` (both at zero HP), and `undecided` (both alive). Turns and events count executed actions, including actions replayed after a restore. `output` holds values from `print` formatted as strings.

### Deep recursion

Each script run or REPL session starts with a limit of 1000 active calls. Use `setCallDepthLimit(2500)` to raise it for the current run or session. The setter returns the old limit, so `var previous = setCallDepthLimit(2500);` lets you restore it later with `setCallDepthLimit(previous);`.

The setting takes effect on the next call, and calls already in progress can finish. The setter itself remains callable at the limit. An ordinary call that would exceed the limit raises `[line N] Runtime error: Stack overflow.` and exits 70 in file mode. The REPL returns to the prompt with its current setting.

The parser also rejects source that exceeds its fixed syntax nesting budget of 1000 levels. This applies to statements and expression trees and is independent of the runtime call limit.

### Truthiness
Only `false` and `nil` are falsey. Everything else is truthy, including `0`, `""`, and `"false"`. So `!0` is `false` and `!nil` is `true`. This is the Lox rule, written once in one function (`isTruthy`).

### Operators and type checking
| Operator | Accepts | Otherwise |
|---|---|---|
| unary `-` | number | `Operand must be a number.` |
| `-` `*` `/` | two numbers | `Operands must be numbers.` |
| `<` `<=` `>` `>=` | two numbers, returns bool | `Operands must be numbers.` |
| `+` | two numbers (add) or two strings (concatenate) | `Operands must be two numbers or two strings.` |
| `==` `!=` | any two values | never an error |

- `+` does not coerce: `"a" + 1` is a runtime error.
- Equality compares primitives by value, so `"ab" == "ab"` is `true`. Functions compare by identity, so an alias compares equal to the original function and separately created closures compare unequal.
- Mismatched types are simply unequal: `1 == "1"` is `false`, not an error. `nil == nil` is `true`.

### `and` / `or`
Short-circuiting, and they return the deciding operand rather than a boolean: `nil or "x"` is `x`, `false and 1` is `false`, `1 and 2` is `2`. The right side is not evaluated when the left already decides the result. Truthiness is the same `isTruthy` rule as `!`.

### Division by zero
Division by zero is a runtime error: `[line N] Runtime error: Division by zero.`, exit 70 in file mode. We rejected the IEEE 754 route (printing `Infinity`) because Cardist scripts compute damage, block and costs. An `Infinity` or `NaN` would flow silently into a later calculation, while an error points at the faulty line immediately.

### Internal failures
If the evaluator itself hits an unexpected Go panic during expression evaluation or a combat hook, it reports a runtime error (exit 70 in file mode) instead of a stack trace.

### Statement terminator and identifiers
In `--eval`, a `;` after an expression is optional; the parser consumes it if present, so each expression in a file is evaluated and printed in source order. Most test files in `tests/lab3` end expressions in `;` for readability.

### Errors and execution

File mode scans and parses the whole file before evaluation. A lexical or syntax error produces diagnostics on stderr, no stdout, and exit 65. A runtime error stops execution, reports `[line N] Runtime error: <message>` on stderr, and exits 70. Values printed before that runtime error remain on stdout; subsequent code does not run.

Type errors report `Operand must be a number.`, `Operands must be numbers.`, or, for `+`, `Operands must be two numbers or two strings.` Division by zero reports `Division by zero.` The REPL reports errors, abandons the rest of the current input line, and accepts the next line.

## Design rationale
Keywords split into two tiers: general-purpose control flow (`var`, `if`, `while`) and combat-domain vocabulary (`card`, `enemy`, `artifact`, `intent`, `deal`, `apply`). The domain tier is deliberately close to how PVE card games UI describes things — "deal 6 damage," "apply 2 weak"  so a rules author's script reads like a card's actual tooltip. `intent` was included to dictate what the enemy does at the end of the turn, it's cheap to reserve as a keyword now and expensive to retrofit into existing tests once card scripts already use `intent` as a bare identifier. `elixir` and `artifact` share most of ‘card’'s shape (a name and an effect block) but are kept as separate keywords rather than folded into one generic `item` block, since the design would treat trigger timing differently enough that conflating them now would make Lab 2's grammar harder to write correctly.

Strings are single-line so an unterminated string is caught at the end of its own line rather than swallowing the rest of the file, which keeps error line numbers honest.

## Testing conventions

| Folder | Activity | Mode | Flag |
|---|---|---|---|
| tests/lab1 | Scanner | sidecar | `--tokenize` |
| tests/lab2 | Parser | sidecar | `--parse` |
| tests/lab3 | Evaluator | inline | `--eval` |
| tests/lab4 | Context | inline | none |
| tests/lab5 | Functions | inline | none |

Use the checked-in harness with `python3 run_tests.py tests/labN`, where `N` is 0 through 5.

Run locally with:

```bash
./build.sh
python3 run_tests.py tests/lab0
python3 run_tests.py tests/lab1
python3 run_tests.py tests/lab2
python3 run_tests.py tests/lab3
python3 run_tests.py tests/lab4
python3 run_tests.py tests/lab5
./tests/repl_block_error.sh
go test ./...
bash tests/combat_modes.sh
```

Lab 3 uses inline `// expect: value`, `// expect error: message` (exit 65), and `// expect runtime error: message` (exit 70). Error annotations contain message text without line prefixes. Keep one error annotation per file. To verify an assertion is active, temporarily change an expected value, confirm the harness fails, restore it, and rerun. CI runs all six folders (lab0 through lab5) and the REPL regression script.

### Inline annotations (Labs 3–5)

tests/lab4 runs plain ./run <file>, no flag.

`tests/lab3` uses inline mode with `comment_prefix: "//"`. Each test file holds the program and its expectations:
```
3 + 4; // expect: 7
"a" - 1; // expect runtime error: Operands must be numbers.
```
Error tests are one case per file, and the annotation holds only the message, never the `[line N]` prefix.

## Sample code

Run the [authored duel](examples/authored_duel.crd) with `./run examples/authored_duel.crd`. It defines a card and an enemy, restores a turn checkpoint, replays a hand, and prints an interpolated tooltip. The [enemy AI example](examples/enemy_ai.crd) also runs with `./run examples/enemy_ai.crd`.

The following input illustrates token output for an early syntax sketch.

```
card "Strike" {
  cost 1;
  effect(target) {
    deal(target, 6);
  }
}
```

(A more elaborate `enemy "Cultist" { intent { ... } }` block scans the
same way — `intent`, `if`, `turn`, `player`, and comparison operators
all resolve to their own token types.)

Running this script registers the Strike card.

Output (`--tokenize` on just the "Strike" card above):

```
Token(type=CARD, lexeme=card, literal=null, line=1)
Token(type=STRING, lexeme="Strike", literal=Strike, line=1)
Token(type=LEFT_BRACE, lexeme={, literal=null, line=1)
Token(type=COST, lexeme=cost, literal=null, line=2)
Token(type=NUMBER, lexeme=1, literal=1, line=2)
Token(type=SEMI_COLON, lexeme=;, literal=null, line=2)
Token(type=EFFECT, lexeme=effect, literal=null, line=3)
Token(type=LEFT_PAREN, lexeme=(, literal=null, line=3)
Token(type=IDENTIFIER, lexeme=target, literal=null, line=3)
Token(type=RIGHT_PAREN, lexeme=), literal=null, line=3)
Token(type=LEFT_BRACE, lexeme={, literal=null, line=3)
Token(type=DEAL, lexeme=deal, literal=null, line=4)
Token(type=LEFT_PAREN, lexeme=(, literal=null, line=4)
Token(type=IDENTIFIER, lexeme=target, literal=null, line=4)
Token(type=COMMA, lexeme=,, literal=null, line=4)
Token(type=NUMBER, lexeme=6, literal=6, line=4)
Token(type=RIGHT_PAREN, lexeme=), literal=null, line=4)
Token(type=SEMI_COLON, lexeme=;, literal=null, line=4)
Token(type=RIGHT_BRACE, lexeme=}, literal=null, line=5)
Token(type=RIGHT_BRACE, lexeme=}, literal=null, line=6)
Token(type=EOF, lexeme=, literal=null, line=7)
```

## Known limitations

- Strings cannot span lines.
- Decimals must have a present whole number followed by '.' then at least one digit after it(Defense mechanism; poka-yoke)
- If a file has any lexical error, no tokens are printed for it: the whole file is rejected ("nothing about a rejected file belongs on stdout").
- No block comments.
- Numeric overflow can yield `Infinity`. Arithmetic on infinite amounts, such as `Infinity - Infinity`, can leave script-managed combat stats as `NaN`.
- The REPL reads one line per entry, so a block has to fit on one line there.
- The call-depth setting is capped at 10000 to limit growth of the host stack.
- Played and banished cards leave the hand permanently. Draws stop when the draw pile is empty.
- `turn`, `block`, `card`, `enemy`, `player` and the other domain keywords are
  reserved, so they can't be declared with `var` or used as parameter names.

## Changelog

| Activity | What changed in the language |
|---|---|
| Lab 1 | Scanner, initial keyword list, token format frozen. |
| Lab 2 | Parser and AST: expression grammar with precedence, `--parse` output format, syntax errors (exit 65). |
| Lab 3 | Evaluator: `--eval`, value printing rules, truthiness, runtime errors (exit 70), division by zero is an error. REPL prints values. |
| Lab 4 | Statements and state: `print` and expression statements, `var` declarations, variable lookup, assignment with parse-time target check. Plain `./run <file>` executes a script. The parser attempts to recover at statement boundaries before exit 65. |
| Lab 5 | Control flow and functions: `for` (desugared to `while` in the parser), `elseif`, short-circuit `and`/`or`, function calls with arity checks, native functions including `clock`, `str` and `setCallDepthLimit`, and a call-depth guard that defaults to 1000. |
| Lab 5 audit | Aligned the README with the interpreter, documented the showcase and test commands, and added coverage for live closure lookup and REPL recovery after a failed function call. |
| Playable combat | Added player, enemy, card, status, artifact and elixir definitions, card play and token cards, and turn hooks for artifacts, enemy intent and status ticks. |
| Combat authoring | Added card effects, enemy intents, checkpoints, tracing, JSON battle reports, full-script inspection, and string interpolation. |

## Bug log

| Bug | What broke | Fix |
|---|---|---|
| Rejected files leaked partial output | Tokens printed to stdout as scanning happened, so a rejected file still showed partial tokens before the error — violated "nothing about a rejected file belongs on stdout" | Buffer all tokens, only flush to stdout if the scan succeeded |
| `HadError`/`ErrorFound` visibility | The scanner initially exposed no error status to the `main` package | Added the exported `ErrorFound()` method (`2c3e84f`) |
| Missing `reader.Err()` check | The `bufio.Scanner` loop alone cannot distinguish normal EOF from an actual stdin read failure | Added the check with the REPL (`b3c1351`); exit code `1` on a genuine read error |
| `TokenType.String()` missing 8 cases | `print`, `return`, `for`, `function`/`func`, `break`, `continue`, `elseif`, `switch` all printed `type=UNKNOWN` despite being correctly recognized as keywords internally | Added the missing `case` statements |
| `operators.expected` CRLF mismatch | CRLF in an `.expected` file can differ from the interpreter's LF output in a byte-for-byte comparison | Added `.gitattributes` (`* text=auto eol=lf`) to normalize line endings (`806d67d`) |
| `tests/lab0` regression | Rewriting `main.go` for `--tokenize` accidentally hijacked plain `./run <file>` to always reject with "not implemented until Lab 4," breaking Lab 0's original echo-the-file contract | Split into `runEcho()` (Lab 0's placeholder) vs `runFile()` (Lab 1's real scanning). Lab 4 replaced `runEcho()` with script execution |
| Keywords table broken Markdown | Table split into two blocks mid-document with no header/separator on the second half, plus a duplicated `or` row | Merged into one continuous table |
| README/scanner drift on strings | README said strings can't span lines; scanner allowed it and incremented the line counter in two places | Scanner now rejects a newline inside a string; only `scanToken` counts lines |
| Error message drift | README showed `Unexpected character '$'.`; scanner printed `Unexpected character: $` | Scanner message now matches the README; multi-byte characters reported once |
| REPL printed the wrong thing for Lab 1 | REPL printed parse trees instead of tokens | `replParses` switch in `main.go`; Lab 1 setting prints tokens |
| README/parser drift on statement terminator | README said "Statement terminator: none"; `Parser.Parse()` then required `;` after every expression for `--parse` | Documented the split: none at the scanner level, `;` originally required for `--parse`'s expression-splitting rule. Semicolons became optional in expression mode (`4b9e82d`) |
| README claimed `=` was parsed | Operators table listed assignment at precedence 1 with no caveat; `parser.go` had no assignment rule (`expression` called `or` directly) | Noted in the table that `=` is scanned/reserved but deferred until variable statements exist |
| Parsing stopped at the first bad statement | Early script parsing stopped when a declaration set the error flag. | Added synchronization in `declaration()` (`d856aa4`) and tracked block depth while parsing nested blocks (`3554ce9`). |
| Runaway recursion | Calls had no interpreter-level depth limit. | Added an active-call limit that reports `Stack overflow.` (`4f98885`). |
