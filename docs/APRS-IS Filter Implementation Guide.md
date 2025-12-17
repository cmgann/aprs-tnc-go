## APRS-IS Filter Implementation Guide

The filter string is sent as part of the login line: `user MYCALL-SSID pass -1 vers GoAPRS 1.0 filter FILTER_STRING`

### 1. Geographic Filters

These filters select packets based on the geographical location of the transmitting station.

| Filter Type | Syntax | Description | Example |
| --- | --- | --- | --- |
| **Radius** (`r`) | `r/lat/lon/dist` | Selects all stations within a circular radius (`dist` in km) of a specified latitude (`lat`) and longitude (`lon`). | `r/40.71/-74.01/50` (50km around NYC) |
| **Area** (`a`) | `a/lat1/lon1/lat2/lon2` | Selects stations within a rectangular area defined by two corner coordinates. | `a/33.0/-118.0/35.0/-117.0` (A specific California box) |

### 2. Callsign & Source Filters

These filters select packets based on the transmitting or destination callsign.

| Filter Type | Syntax | Description | Example |
| --- | --- | --- | --- |
| **Source Callsign** (`b`) | `b/callsign` | Selects packets **from** a specific callsign (source). Case-insensitive. | `b/WA7ABU` (Only packets sent by WA7ABU) |
| **Destination Callsign** (`d`) | `d/callsign` | Selects packets **addressed to** a specific callsign (destination). Often used for messages. | `d/N0CALL` (Only messages meant for N0CALL) |
| **Source Prefix** (`p`) | `p/prefix` | Selects packets from stations whose callsign begins with the given prefix. | `p/K6` (All K6-prefixed callsigns) |

### 3. Data Type Filters

These filters select packets based on the type of data they contain (indicated by the data type identifier in the packet payload).

| Filter Type | Syntax | Description | Example |
| --- | --- | --- | --- |
| **Type** (`t`) | `t/[type1][type2]...` | Selects packets matching one or more specific APRS data types. | `t/p` (Only Position reports) |
| **No Type** (`n`) | `n/[type1][type2]...` | Selects packets *excluding* one or more specific APRS data types. | `n/m` (All packets *except* weather) |

| Common Type Codes for `t/` and `n/` |  |
| --- | --- |
| `p` | Position Reports (with compressed or uncompressed location) |
| `t` | Telemetry Data |
| `m` | Weather Data (METAR, Mic-E, or raw WX) |
| `q` | Query/Report/Status |
| `o` | Objects and Items |
| `a` | Station Announcements (`:` or `;` data type) |
| `l` | Message Packets (`:` or `_` data type) |

### 4. Special Use Filters

These are filters for specific use cases, such as I-Gates or status reports.

| Filter Type | Syntax | Description | Example |
| --- | --- | --- | --- |
| **My Filter** (`m`) | `m/dist` | Selects stations within a radius (`dist` in km) of the **last known position** of your logged-in station's callsign. | `m/100` (100km radius around my station) |
| **I-Gate Filter** (`i`) | `i/[type]` | A special filter for I-Gates. `i/0` means "only show packets heard by RF that are within 10km of my location." | `i/0` (Standard I-Gate receive filter) |

---

## Combining Filters (AND / OR)

You can combine filters to create highly specific views of the APRS network.

### OR Operation (Using Commas `,`)

Using a comma selects packets that match **any** of the specified filters. This is the most common way to combine filters.

* **Example:** Get all packets from callsign `K7YEL` **OR** all packets within 50km of Seattle.
`filter b/K7YEL,r/47.6/-122.3/50`

### AND Operation (Using Semicolons `;`)

Using a semicolon selects packets that must match **both** specified filters.

* **Example:** Get position reports (`t/p`) **AND** only from stations in the state of Arizona (using a rough area filter).
`filter t/p;a/31.3/-114.8/37.0/-109.0`

### Implementation Tip for Your Package:

When implementing the `Filter` type in your Go package, ensure you are simply passing the user's raw, comma/semicolon-separated string to the server after prefixing it with `" filter "`. The server handles the logic of AND/OR and application of all the rules.
