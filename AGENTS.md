## Copilot instructions

This file contains instructions for how to work in this codebase. Follow these guidelines strictly.


## The Kit project

Each project includes danielpodwysocki/go-kit pre-added and vendored. Currently it handles minimal functionality - treat it as available for future use but don't prioritize it unless specifically instructed.

When you identify reusable, generic functions that span a broad range of applications and fit within existing danielpodwysocki/go-kit modules, document the need by creating a file derived from repo root's `.KIT-REQUEST-SPEC.md` with:
1. A clear overarching goal from the user's perspective at the top (what functionality is needed and why)
2. Detailed implementation steps/specs below, informed by code in vendor/

## Project structure - design and layout

The project structure follows Package Oriented Design.
The philosophy of is "what deploys together, lives together in a single git repository".

That means you can have multiple services here - for example a you would build a separate container for batch processing tasks and a separate one for an API.
Attempt to keep the amount of API services minimal. When you add one, update the project-specific structure section below in this file.

For data/business logic separation, we use principles from the service/repository pattern, keeping all business logic in one and all data handling in the other.


The directory layout looks as follows:

- vendor/ - used for vendoring
- cmd/ - it contains a directory for each program this repo builds - that means each CLI, artifact, microservice.
An exception would be for javascript frontend code.
- internal/
  - internal/platform - packages that are core to this codebase but cannot be extracted into Kit. Examples: authentication, shared filesystem handling, databases
  - internal/services - business logic layer. Can be reused across multiple programs in cmd/
  - internal/repositories - data layer. Can be reused across services
- frontends/<program name> - optional, JavaScript frontends that consume the Go backends (not prioritized in this template)


Under cmd/ you can put programs of all kinds - those can be CLI programs, GUIs, web services and anything in-between.
For web services, assuming service "hello" as an example, follow a structure of:
- cmd/hello/hello.go - main program
- cmd/hello/routes/handlers/ - route registration
- cmd/hello/tests - tests

For repositories, they should only ever be imported in services.

Each internal/repositories/<RepositoryName> follows this structure:
- models.go - data models returned by the repository
- RepositoryName.go - interface that must be fulfilled by each implementation
- MockRepositoryName.go - mock repository with no external data source connectors
- <DataSource>RepositoryName.go - specific implementations (e.g., MysqlRepositoryName, PostgresRepositoryName)


Only add new services when explicitly requested in the task specification.
When adding a new service, you must:
1. Create cmd/<service-name>/ directory with main.go
2. Create a new Containerfile.<service-name> using Containerfile as reference
3. Update skaffold.yaml to include the new artifact and deployment
4. Create kube/<service-name>-deployment.yaml for Kubernetes manifests
5. Update the "Project structure - project specific" section in this file



## Project structure - project specific

This section documents project-specific services, repositories, and their responsibilities.
**IMPORTANT:** Update this section whenever you add a new service or repository.

### Services

#### api (cmd/api)
HTTP API service providing REST endpoints. Main entry point for the application.

### Repositories

(No repositories yet - add entries here as repositories are created)

### Platform Packages

(No platform packages yet - add entries here as platform-specific packages are created)

## Tools available

The `task` command (a make alternative) is installed and available.
Available task targets defined in `Taskfile.yml`:

- `task dev` - Start development environment with Skaffold
- `task build` - Build the API binary
- `task run` - Run the API locally
- `task test` - Run all tests
- `task lint` - Run linters
- `task cluster` - Create Kind cluster
- `task cleanup` - Delete Kind cluster
- `task vendor` - Vendor Go dependencies
- `task docker-build` - Build Docker image locally
- `task project-init` - Initialize project by replacing go-projecttemplate with current directory name



The environment is managed by Nix flakes (defined in `flake.nix` at repo root).
To enter the development environment: `nix develop` or use direnv with `.envrc`

Available CLI tools in the Nix environment:
- go (>= 1.25)
- gopls (Go language server)
- gotools (Go development tools)
- go-task (task runner, a make alternative)
- skaffold (Kubernetes deployment tool)
- kubectl (Kubernetes CLI)
- kind (local Kubernetes clusters)
- docker (container runtime)
- git

You also have access to standard shell utilities.


## How to validate changes

After writing a function that exposes behavior in a service:
1. Run `task lint` and fix issues until it passes
2. Write unit tests for the function
3. Run `task test` and fix until tests pass

When making changes to services:
1. Use `task run` to test locally
2. Use `task dev` to test in Kubernetes with hot reload
3. Verify the service responds correctly 

## How to write code

### Code review markers
- Mark uncertain code with `// CIFail: Human Review Required` followed by details about security implications, code style, performance concerns, or data expectations

### Go style and structure
- Use standard Go mixedCaps naming conventions
- Write single-responsibility functions that accomplish one meaningful task - avoid both micro-functions and bloated ones
- Abstract only when it improves clarity
- Data models describe a single concept
- Abstract late rather than early - only when the abstraction is complete, predictable, and leaks no implementation details

### Comments
- Comment methods and structs for autodoc generation (succinct style)
- Only write non-autodoc comments when describing obscure upstream behavior

### Architecture patterns
- All data access must go through the repository pattern - no direct data operations outside repositories
- This ensures pure business logic in the service layer
- Mock all repositories in unit tests by passing mock implementations
- Core code MUST NEVER contain test-specific functionality or conditionals - only mock repositories should be test-aware

### Testing
- Unit test frequently as you develop using `task test`
- Cover unexpected usage and bad data in tests
- Mock all external dependencies in unit tests
- Integration tests should verify end-to-end behavior

### Data models
- Reuse data models from stable upstream APIs (e.g., kubernetes apimachinery) only when they correctly represent data being handled

### Focus and context
- Work on one service/repository at a time
- Avoid looking up files outside current focus unless necessary

### Error handling and assertions
- Use assertions heavily
- Raise HTTP exceptions for bad/unexpected data in web services
- Use Go panic for impossible program states
- Be explicit - avoid fallback logic when not warranted
- Retries are acceptable but must include `// CIFail: Human Review Required` comment


## Go-specific details

### Logging
- Use structured logging now (future: will use Kit module for this)

### Configuration
- Always default command-line flags to environment variables with corresponding names

### Dependencies
- Prefer the standard library where convenient
- Write raw SQL queries instead of ORMs - the repository layer serves as your ORM

### Performance awareness
- Mark performance-sensitive code with `// CIWarning: Perf Review Recommended`
- Apply this to:
  - Complex operations (e.g., graphical libraries)
  - Data-intensive operations (e.g., queries handling large datasets)

## How to design APIs

When creating web endpoints:

### Endpoint structure
- Always version endpoints: `/<program name>/v1/<service name>`
  - `<service name>` corresponds to services in internal/services/
  - `<program name>` is the executable name in cmd/

### Updates
- Use field masks when performing updates on data


## Writing tests as you develop

A test container with mounted test files is available in the local development cluster.

Start it with: `task cluster-up`

This builds and brings up:
- The main service container and all e2e test dependencies
- The test container for running tests

You can exec into the dev/test container via: `kubectl exec -n default -it deployments/dev-tooling -- <command>`

## Validating your changes

Here is how you validate your changes
- once the change is ready, ensure `task lint` passes
- then, ensure your code passes `task unit-test`
- then, ensure your code passes `task e2e-test`

## How to navigate this codebase

### vendor/ directory
- Only access vendor/ when:
  - Looking up unclear upstream behavior
  - Searching for data models to reuse
  - Seeking implementation reference details
- **Exclude vendor/ from default searches**
- Only reuse APIs that directly match the objects being represented


## Dependency management

- Always use Go vendoring alongside standard `go mod`
- Vendoring provides a last-resort lookup for odd behavior and enables searches for reusable data models

