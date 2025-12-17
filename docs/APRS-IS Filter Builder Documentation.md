# APRS-IS Filter Builder Documentation

The `FilterBuilder` provides a **fluent API** to safely construct complex filter strings for the APRS Internet Service (APRS-IS) login process. This eliminates the need to manually manage commas (OR) and semicolons (AND) in raw strings, ensuring your filter is always correctly formatted.

## How to Use the Builder

All filter construction starts with the `Filter()` constructor and ends with the `.Build()` method. The intermediate methods are chained together to define the filter's logic.

1. Starting and Finalizing the Filter

|Function|Purpose|Example|
|----|----|----|
|`Filter()`|Initializes and returns a new `FilterBuilder` instance.|`f := aprsis.Filter()`|
|`.Build()`|Finalizes the chain, concatenates all clauses, and adds the required `" filter "` prefix. |	`filterString := f.Build()`|


2. Defining Logical Operators (AND / OR)

The operators must be explicitly called between filter clauses.


|Operator Method|	APRS-IS Separator|	Logic	|Description|
|----|	----|	----	|----|
|`.Or()`|	`,` (Comma)|	OR	|The next filter clause will be evaluated independently. (Used for broad inclusion).|
|`.And()`|	`;` (Semicolon)|	AND	|The next filter clause will narrow the results of the preceding clause. (Used for strict exclusion).|

**Note on Chaining:** The first filter clause in the chain is added without an operator. Subsequent clauses are prefixed by the last operator called (.And() or .Or()).

3. Available Filter Methods

These methods add a specific filter clause to your chain. All callsigns are converted to uppercase.

|Method|	Filter Type|	Parameters	|APRS-IS Clause Example|
|-----|-----|-----|-----|
|`.FromCallsign(callsign)`|	Source Callsign|	`string`|	`b/KC9TUF` (Selects packets from this station)|
|`.ToCallsign(callsign)`|	Destination Callsign|	`string`	|`d/W5XJ` (Selects packets addressed to this station)|
|`.InRadius(lat, lon, distKm)`|	Geographic Radius|	`float64, float64, int`|	`r/32.7700/-96.7900/50` (50km radius)|
|`.OfType(types)`|	Data Type|	`string` (e.g., "pmt")|	`t/pm` (Selects Position and Weather packets)|
|`.NotOfType(types)`|	Exclude Data Type|	`string` (e.g., "T")|	`n/t` (Excludes Telemetry packets)|

## Usage Examples

**Example 1: Simple OR Logic**

Select packets from either source KJ5EHH OR destination W5XJ.

```Go
filter := aprsis.NewFilter().
    FromCallsign("kj5ehh"). // Clause 1: b/KJ5EHH
    Or().                   // Operator: ,
    ToCallsign("w5xj").     // Clause 2: d/W5XJ
    Build()

// Result: " filter b/KJ5EHH,d/W5XJ"
```

**Example 2: Simple AND Logic**

Select packets that are Position Reports AND are within a 50km radius of Dallas (32.77, -96.79).

```Go
filter := aprsis.NewFilter().
    OfType("p"). // Clause 1: t/P
    And().       // Operator: ;
    InRadius(32.77, -96.79, 50). // Clause 2: r/32.7700/-96.7900/50
    Build()

// Result: " filter t/P;r/32.7700/-96.7900/50"
```

**Example 3: Complex Chaining (AND and OR Mix)**

Select packets that match (Position Reports AND 50km Radius) OR (Source Callsign is KC9TUF).

```Go
filter := aprsis.NewFilter().
    // --- Group 1 (AND) ---
    OfType("p").
    And().
    InRadius(40.71, -74.01, 50). // This completes the t/p;r/... group
    
    // --- Operator for Next Group ---
    Or().
    
    // --- Group 2 (Single Clause) ---
    FromCallsign("KC9TUF").
    Build()

// Result: " filter t/P;r/40.7100/-74.0100/50,b/KC9TUF"
```