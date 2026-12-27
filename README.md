# GraphQLS to AsciiDoc

A powerful CLI tool that converts GraphQL schema files (.graphqls) to comprehensive AsciiDoc documentation with rich formatting, cross-references, and professional styling.

## Features

### 🚀 Core Functionality
- **Complete GraphQL Support**: Queries, Mutations, Subscriptions, Types, Enums, Inputs, Directives, and Scalars
- **Multi-file Support**: Process single files or combine multiple schema files using glob patterns
- **Rich Documentation**: Converts GraphQL descriptions to formatted AsciiDoc with tables, cross-references, and metadata
- **Catalogue Mode**: Generate quick reference tables of queries, mutations, and subscriptions with introductory text
- **Flexible Output**: Configurable sections with command-line flags to include/exclude specific parts

### 📝 Advanced Markup Support
- **Admonition Blocks**: Convert `**NOTE**:`, `**WARNING**:`, etc. to AsciiDoc admonition blocks
- **Code Callouts**: Automatic conversion of code annotations `(1)`, `// 2`, `# 3`, `/* 4 */` to AsciiDoc callouts `<1>`, `<2>`, etc.
- **Anchors & Cross-References**: Support for `[#anchor]`, `{ref:target}`, and `{link:target|text}` patterns
- **Code Blocks**: Markdown-style ````lang` blocks converted to AsciiDoc `[source,lang]` format
- **Table Conversion**: Markdown tables automatically converted to AsciiDoc format with proper headers
- **AsciiDoc Pass-through**: Existing AsciiDoc tables preserved unchanged for maximum flexibility
- **GraphQL signatures**: Query, mutation and subscription source blocks include IntelliJ language injection comments with the matching root type.
- **Default Values**: Argument and input-field default values rendered in signatures, argument lists, and input tables — including scalar, enum, list, null, and nested-object defaults
- **Deprecated Directives**: Automatic formatting of `@deprecated` annotations

### 🔧 Configuration Options
- **Selective Generation**: Include/exclude sections (mutations, queries, types, etc.)
- **Internal Filtering**: Exclude queries/mutations marked as `INTERNAL`
- **Changelog Integration**: Automatic extraction and formatting of version annotations
- **Cross-Platform**: Supports Linux, macOS, and Windows (amd64 and arm64)

### 📁 Multi-File Schema Support
- **Glob Patterns**: Use patterns like `schemas/**/*.graphqls` to process multiple files
- **Absolute & Relative Paths**: Full support for both absolute (`/home/user/schemas/**/*.graphqls`) and relative (`schemas/**/*.graphqls`) path patterns
- **Mixed Extensions**: Support for `.graphql`, `.graphqls`, and `.gql` files
- **Brace Expansion**: Patterns like `*.{graphql,graphqls}` for multiple extensions
- **Conflict Detection**: Automatic detection of duplicate type definitions across files
- **Deterministic Processing**: Files processed in alphabetical order for consistent output
- **Source Tracking**: Combined schema includes source file comments for debugging

## Installation

### Homebrew (macOS and Linux)
```bash
# Add the tap and install
brew tap bovinemagnet/tap
brew install graphqls-to-asciidoc

# Or install directly
brew install bovinemagnet/tap/graphqls-to-asciidoc
```

### Pre-built Binaries
Download the latest release from the [Releases page](https://github.com/bovinemagnet/graphqls-to-asciidoc/releases).

### Build from Source
```bash
git clone https://github.com/bovinemagnet/graphqls-to-asciidoc.git
cd graphqls-to-asciidoc
make build
```

## Usage

### Basic Usage
```bash
# Generate documentation from single file to stdout
graphqls-to-asciidoc -s schema.graphql

# Generate documentation from single file to a file
graphqls-to-asciidoc -s schema.graphql -o documentation.adoc

# Generate documentation from multiple files using patterns
graphqls-to-asciidoc -p "schemas/**/*.graphqls" -o documentation.adoc

# Multiple file extensions
graphqls-to-asciidoc -p "**/*.{graphql,graphqls,gql}" -o full-schema.adoc

# Watch the schema and rebuild on every save, with a dashboard on http://127.0.0.1:8088
graphqls-to-asciidoc -s schema.graphql -o documentation.adoc --daemon
```

See [Daemon mode](#daemon-mode) for the watch options and the Kroki integration.

### Catalogue Mode
Generate a quick reference catalogue of all queries, mutations, and subscriptions:

```bash
# Generate a catalogue from a schema file
graphqls-to-asciidoc -s schema.graphql --catalogue -o api-catalogue.adoc

# Generate catalogue from multiple files
graphqls-to-asciidoc -p "schemas/**/*.graphqls" --catalogue -o api-catalogue.adoc

# Catalogue with filtering
graphqls-to-asciidoc -s schema.graphql --catalogue --exclude-internal -o public-api.adoc
```

The catalogue output includes:
- **Introduction**: Brief overview of GraphQL and its key concepts
- **Queries table**: Quick reference to all available queries with descriptions; add `--inc-signature` to append each operation's full signature (arguments, defaults and return type)
- **Mutations table**: Summary of all mutations for data modification, grouped by `add`/`update`/`delete`/`save` prefix
- **Subscriptions section**: Real-time subscription endpoints (or note if none exist)
- **Status badges**: Items admitted by `--inc-deprecated`, `--inc-preview`, `--inc-legacy` or `--inc-internal` are marked `*DEPRECATED*`, `*PREVIEW*`, `*LEGACY*` or `*INTERNAL*` at the start of their description
- **Metadata**: Generation timestamp (`:revdate:`) and command line used (`:commandline:`)
- **Attributes**: Includes `_attributes.adoc` for consistent styling

### Advanced Usage
```bash
# Single file: Exclude internal queries and disable mutations section
graphqls-to-asciidoc -s schema.graphql -o api-docs.adoc -x -m=false

# Multiple files: Generate only types and enums using short flags
graphqls-to-asciidoc -p "types/*.graphql" -o types-only.adoc -q=false -m=false

# Multiple files: Generate comprehensive documentation with all sections
graphqls-to-asciidoc -p "schemas/**/*.graphqls" -o full-docs.adoc --subscriptions

# Pattern with verbose logging to see which files were combined
graphqls-to-asciidoc -p "**/*.graphql" -o docs.adoc --verbose

# Check version and help
graphqls-to-asciidoc -v
graphqls-to-asciidoc -h
```

### Pattern Examples

The `--pattern` flag supports various glob patterns for flexible file matching:

```bash
# All .graphql files in current directory
graphqls-to-asciidoc -p "*.graphql"

# All GraphQL files recursively
graphqls-to-asciidoc -p "**/*.graphqls"

# Multiple extensions using brace expansion
graphqls-to-asciidoc -p "**/*.{graphql,graphqls,gql}"

# Specific subdirectory
graphqls-to-asciidoc -p "schemas/types/*.graphql"

# Complex pattern with prefix
graphqls-to-asciidoc -p "api/v1/**/*.{graphql,graphqls}"

# Absolute paths are fully supported
graphqls-to-asciidoc -p "/home/user/project/src/**/*.graphqls"

# Mixed relative and absolute patterns work
graphqls-to-asciidoc -p "/absolute/path/**/*.graphql"
```

**Important Notes:**
- **Absolute and Relative Paths**: Both absolute paths (e.g., `/home/user/schemas/**/*.graphqls`) and relative paths (e.g., `schemas/**/*.graphqls`) are fully supported
- **GraphQL Ordering**: GraphQL doesn't require specific ordering of type definitions - the parser handles dependencies automatically
- **Deterministic Processing**: Files are processed in alphabetical order for consistent output across runs
- **Conflict Detection**: Duplicate type definitions across files will trigger a clear error message
- **Debugging**: Use `--verbose` to see exactly which files are being combined and their processing order

### Command-Line Options

#### Core Options
| Flag | Short | Description | Default |
|------|-------|-------------|---------|
| `--schema` | `-s` | Path to GraphQL schema file (single file mode) | - |
| `--pattern` | `-p` | Pattern to match multiple GraphQL schema files | - |
| `--output` | `-o` | Output file path | stdout |
| `--help` | `-h` | Show detailed help information | - |
| `--version` | `-v` | Show version information | - |

**Note:** Either `--schema` or `--pattern` is required, but not both.

#### Control Options
| Flag | Short | Description | Default |
|------|-------|-------------|---------|
| `--catalogue` | - | Generate quick reference catalogue (queries, mutations, subscriptions tables only) | false |
| `--sub-title` | - | Optional subtitle for catalogue (e.g., 'Activities') | - |
| `--exclude-internal` | `-x` | Exclude queries/mutations marked as INTERNAL (deprecated, use `--inc-internal` instead) | false |
| `--verbose` | - | Enable verbose logging with processing metrics | false |

#### Filtering Options
| Flag | Description | Default |
|------|-------------|---------|
| `--inc-internal` | Include internal queries/mutations (those starting with 'internal' or marked INTERNAL) | false |
| `--inc-deprecated` | Include deprecated queries/mutations (those with @deprecated directive or marked deprecated) | false |
| `--inc-preview` | Include preview queries/mutations (those marked as PREVIEW) | false |
| `--inc-legacy` | Include legacy queries/mutations (those marked as LEGACY) | false |
| `--inc-zero` | Include items with version 0.0.0 or 0.0.0.0 | false |
| `--inc-changelog` | Include changelog information in catalogue descriptions | false |
| `--inc-signature` | Include the full operation signature in catalogue descriptions | false |

#### Section Control
| Flag | Short | Description | Default |
|------|-------|-------------|---------|
| `--queries` | `-q` | Include queries section | true |
| `--mutations` | `-m` | Include mutations section | true |
| `--subscriptions` | - | Include subscriptions section | false |
| `--types` | `-t` | Include types section | true |
| `--enums` | `-e` | Include enums section | true |
| `--inputs` | `-i` | Include inputs section | true |
| `--directives` | `-d` | Include directives section | true |
| `--scalars` | - | Include scalars section | true |

#### Daemon Options

See [Daemon mode](#daemon-mode) for a full description of watch-and-serve behaviour.

| Flag | Description | Default |
|------|-------------|---------|
| `--daemon` | Watch the schema files and serve a dashboard, rebuilding on change (requires `-o`/`--output`) | false |
| `--daemon-addr` | Dashboard listen address | `127.0.0.1:8088` |
| `--debounce` | Quiet period after the last change before rebuilding | `5s` |
| `--watch-mode` | Watch backend: `auto`, `fsnotify` or `poll` | `auto` |
| `--poll-interval` | Filesystem scan interval used by the polling backend | `1s` |
| `--kroki-url` | Kroki server used to render diagrams, e.g. `https://kroki.io` | - |

## GraphQL Schema Enhancements

The tool supports rich markup within GraphQL descriptions:

### Admonition Blocks
```graphql
"""
**NOTE**: This query requires authentication.

**WARNING**: Rate limiting applies to this endpoint.

TIP: Use pagination for better performance.
"""
```

### Code Callouts
```graphql
"""
Example usage:

```javascript
const client = new GraphQLClient(endpoint); (1)
const result = await client.request(query); // 2
console.log(result); # 3
```

(1) Initialize the client
(2) Execute the query  
(3) Display results
"""
```

Callout legends are recognised in `(1)`, `# 1` and `/* 1 */` comment styles and
rendered as AsciiDoc callouts. A `#` inside a fenced code block stays a code
comment rather than becoming a heading, and `# tag::NAME[]` in a description is
emitted as an AsciiDoc include tag.

### Anchors and Cross-References
```graphql
"""
[#user-management]
User management operations.

See {ref:authentication} for auth details.
For permissions, check {link:permissions|the permissions guide}.
"""
```

### Tables
```graphql
"""
Search parameters documentation with automatic table conversion:

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| query | String | Yes | Search term to match |
| limit | Int | No | Maximum results (default: 20) |
| offset | Int | No | Starting position (default: 0) |

You can also use existing AsciiDoc table syntax:

[options="header"]
|===
| Setting | Default | Description
| timeout | 30s | Request timeout
| retries | 3 | Max retry attempts
|===
"""
```

### Changelog Annotations
```graphql
"""
User profile data.

add.version: 1.0.0
update.version: 1.2.3
deprecated.version: 2.0.0
"""
```

Every query, mutation, subscription, type, input, enum, scalar and directive gets a
changelog tag pair —
`// tag::query-changelog-<name>[]` … `// end::query-changelog-<name>[]` — whether or
not it carries an annotation. An unannotated item produces an empty pair, so
`include::schema.adoc[tags=query-changelog-Tweet]` resolves without the including
document needing to know which items are annotated.

### Default Values

Default values on field arguments, directive arguments, and input-type fields
are rendered in the generated output — both in operation signatures and in
the argument / field tables. Scalar, enum, list, null, and nested-object
defaults are all supported.

Given this schema fragment:

```graphql
type Query {
  listUsers(
    "Maximum number of items to return."
    limit: Int! = 10
    "Sort order. Defaults to ascending."
    sort: SortOrder = ASC
    "Tag whitelist. Defaults to common draft-tags."
    tags: [String!] = ["draft", "preview"]
    "Middle name. Explicitly defaults to null."
    middleName: String = null
  ): [User!]!
}

input UpdateUserInput {
  displayName: String = ""
  active: Boolean = true
  tags: [String!] = []
}
```

the tool produces (abridged):

```asciidoc
.query: listUsers
[source, kotlin]
----
listUsers(
  limit: Int! = 10 , <1>
  sort: SortOrder = ASC , <2>
  tags: [String!] = ["draft","preview"] , <3>
  middleName: String = null <4>
): [User!]!
----

.Arguments
* `limit : Int! = 10`
* `sort : SortOrder = ASC`
* `tags : [String!] = ["draft","preview"]`
* `middleName : String = null`
```

For input types, defaults appear in a dedicated *Default* column alongside
each field's type and description. See `test/defaults/` for worked fixtures
covering every supported shape (scalar, enum, list, null, nested input,
directive argument, and input-field defaults).

## Daemon mode

`--daemon` watches the schema files, republishes the document when editing
settles, and serves a small dashboard.

```bash
graphqls-to-asciidoc -s schema.graphqls -o docs.adoc --daemon
```

Open http://127.0.0.1:8088 for the dashboard, or
http://127.0.0.1:8088/docs.adoc for the generated document. The document keeps
its `.adoc` extension so a browser preview extension recognises it.

### When a rebuild happens

Two conditions must both hold before the daemon republishes:

- the debounce interval has elapsed since the last change, and
- the same interval has elapsed since the last build.

Saving repeatedly keeps resetting the first condition, so nothing is published
while you are still typing. The **Rebuild now** button on the dashboard ignores
both conditions.

A build that fails leaves the previous document in place and shows the parse
error on the dashboard. The daemon keeps running.

### Daemon flags

| Flag | Default | Purpose |
|---|---|---|
| `--daemon` | `false` | Watch and serve. Requires `-o`/`--output`. |
| `--daemon-addr` | `127.0.0.1:8088` | Dashboard listen address. |
| `--debounce` | `5s` | Quiet period before a rebuild. |
| `--watch-mode` | `auto` | `auto`, `fsnotify` or `poll`. |
| `--poll-interval` | `1s` | Scan interval for the polling backend. |

`auto` uses filesystem notifications and falls back to polling if they are
unavailable, which is the usual outcome on some network and container mounts.
The backend in use is logged at startup and shown on the dashboard.

### Diagrams with Kroki

`--kroki-url` writes `:kroki-server-url:` and `:kroki-fetch-diagram:` into the
generated document, so an Asciidoctor toolchain with the Kroki extension can
render diagrams:

```bash
graphqls-to-asciidoc -s schema.graphqls -o docs.adoc --daemon --kroki-url https://kroki.io
```

In daemon mode the attribute points at the daemon's own `/kroki` path, which
proxies to the configured server so the browser makes same-origin requests. The
dashboard shows whether the server is reachable. The tool does not generate
diagrams itself; it only tells the renderer where Kroki lives.

## Output Format

The generated AsciiDoc includes:

- **Document metadata** with generation timestamp and source file
- **Table of contents** with navigation
- **Comprehensive sections** for each GraphQL construct
- **Cross-referenced types** with clickable links  
- **Formatted tables** for fields, arguments, and parameters
- **AsciiDoc tags** for selective inclusion in larger documents
- **Professional styling** with consistent formatting

### Section Anchors

Every section declares an explicit anchor, so its id is the same whichever
toolchain renders the document. Auto-generated ids are not: Asciidoctor's defaults
produce `_types` where Antora's produce `types`.

| Section | Anchor |
|---|---|
| Summary tables | `queries`, `mutations`, `subscriptions` |
| Detail sections | `query`, `mutation`, `subscription` |
| Type definitions | `types`, `enums`, `inputs`, `directives`, `scalars` |
| Individual items | `query_<snake_name>`, `mutation_<snake_name>`, `type_<snake_name>`, … |

> **Changed:** the mutation detail section previously carried the anchor `[[mutations]]`,
> which collided with the auto-generated id of the `== Mutations` summary table and made
> Asciidoctor warn `id assigned to section already in use: mutations`. It is now
> `[[mutation]]` under the heading `== Mutation`.
>
> **Changed:** query, subscription and directive anchors were built by lower-casing the
> name and are now snake_case like every other construct, so `<<query_featuredtweets>>`
> becomes `<<query_featured_tweets>>`.

## Examples

The [test](test/) directory contains comprehensive examples:

### Single File Examples
- **Input**: [schema.graphql](test/schema.graphql) - Feature-rich GraphQL schema
- **Output**: [schema.adoc](test/schema.adoc) - Generated AsciiDoc documentation

### Multi-File Examples
- **Input**: [test/multi-schema/](test/multi-schema/) - Multiple schema files split by domain:
  - `schema.graphql` - Root Query, Mutation, and Subscription definitions
  - `users.graphql` - User-related types and inputs
  - `posts.graphqls` - Post-related types, enums, and inputs  
  - `scalars.gql` - Custom scalar definitions

```bash
# Generate documentation from the multi-file example
graphqls-to-asciidoc -p "test/multi-schema/*.{graphql,graphqls,gql}" -o multi-schema-docs.adoc --verbose

# Example with absolute path (useful for CI/CD pipelines)
graphqls-to-asciidoc -p "/absolute/path/to/schemas/**/*.graphqls" -o docs.adoc --verbose
```

## Development

### Requirements
- Go 1.25+ (set by the `go` directive in `go.mod`)
- Make

### Commands
```bash
# Build the application
make build

# Run tests
make test

# Generate test documentation
make test_doc

# Clean build artifacts  
make clean
```

### Testing
The project includes comprehensive unit tests covering:
- Description processing and markup conversion
- Table conversion (markdown to AsciiDoc) and preservation
- Admonition blocks, code callouts, and anchor processing
- Type name processing and cross-references
- Template rendering and output generation
- Command-line flag handling and validation
- Multi-file pattern matching and schema combining

## Troubleshooting

### Common Pattern Issues

**"No GraphQL schema files found matching pattern"**
- Verify the directory path exists: `ls -la /your/path/to/schemas/`
- Check file extensions are correct (`.graphql`, `.graphqls`, or `.gql`)
- Use `--verbose` to see the search process
- Test with a simpler pattern first: `graphqls-to-asciidoc -p "*.graphql"`

**"Duplicate definition error"**
- This occurs when the same type is defined in multiple files
- Use `--verbose` to see which files contain the conflict
- Consider splitting conflicting types into separate files or removing duplicates

**Pattern syntax examples:**
```bash
# ✅ Correct patterns
graphqls-to-asciidoc -p "schemas/**/*.graphqls"           # Recursive
graphqls-to-asciidoc -p "/home/user/api/**/*.{graphql,graphqls}"  # Absolute + brace expansion  
graphqls-to-asciidoc -p "src/graphql/*.graphql"          # Single directory

# ❌ Common mistakes
graphqls-to-asciidoc -p schemas/**/*.graphqls             # Missing quotes
graphqls-to-asciidoc -p "schemas/*/*.graphqls"           # Single * won't recurse
```

## Schema Requirements

Your GraphQL schema must be valid as the tool relies on [vektah/gqlparser](https://github.com/vektah/gqlparser) for parsing. The tool supports:

- Standard GraphQL syntax (SDL)
- Comments and descriptions
- Custom directives
- Complex type definitions
- Schema extensions

## Contributing

1. Fork the repository
2. Create a feature branch
3. Add tests for new functionality  
4. Ensure all tests pass with `make test`
5. Submit a pull request

## License

This project is licensed under the Apache License 2.0 - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Built with [vektah/gqlparser](https://github.com/vektah/gqlparser) for GraphQL parsing
- Inspired by the need for professional GraphQL API documentation
- Uses Go's powerful template system for flexible output generation
