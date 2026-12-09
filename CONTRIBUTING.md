# Contributing to Ripple | Go

If you're reading this, you're definitely awesome! <br /> The following is a set
of guidelines for contributing to Ripple Go SDK, which are hosted in the
[GitHub](https://github.com/Tap30/ripple-go). These are mostly guidelines, not
rules. Use your best judgment, and feel free to propose changes to this document
in a pull request.

## Code of Conduct

This project and everyone participating in it is governed by the
[Code of Conduct](https://github.com/Tap30/ripple-go/blob/main/CODE_OF_CONDUCT.md).
By participating, you are expected to uphold this code.

## A large spectrum of contributions

There are many ways to contribute, code contribution is one aspect of it. For
instance, documentation improvements are as important as code changes.

## Your first Pull Request

Working on your first Pull Request? You can learn how from this free video
series:

[How to Contribute to an Open Source Project on GitHub](https://egghead.io/courses/how-to-contribute-to-an-open-source-project-on-github)

To help you get your feet wet and get you familiar with our contribution
process, we have a list of
[good first issues](https://github.com/Tap30/ripple-go/issues?q=is:open+is:issue+label:"good+first+issue")
that contain changes that have a relatively limited scope. This label means that
there is already a working solution to the issue in the discussion section.
Therefore, it is a great place to get started.

We also have a list of
[good to take issues](https://github.com/Tap30/ripple-go/issues?q=is:open+is:issue+label:"good+to+take").
This label is set when there has been already some discussion about the solution
and it is clear in which direction to go. These issues are good for developers
that want to reduce the chance of going down a rabbit hole.

You can also work on any other issue you choose to. The "good first" and "good
to take" issues are just issues where we have a clear picture about scope and
timeline. Pull requests working on other issues or completely new problems may
take a bit longer to review when they don't fit into our current development
cycle.

If you decide to fix an issue, please be sure to check the comment thread in
case somebody is already working on a fix. If nobody is working on it at the
moment, please leave a comment stating that you have started to work on it so
other people don't accidentally duplicate your effort.

If somebody claims an issue but doesn't follow up for more than a week, it's
fine to take it over but you should still leave a comment. If there has been no
activity on the issue for 7 to 14 days, it is safe to assume that nobody is
working on it.

## Sending a Pull Request

Pull Requests are always welcome, but, before working on a large change, it is
best to open an issue first to discuss it with the maintainers.

When in doubt, keep your Pull Requests small. To give a Pull Request the best
chance of getting accepted, don't bundle more than one feature or bug fix per
Pull Request. It's often best to create two smaller Pull Requests than one big
one.

1. Fork the repository.

2. Clone the fork to your local machine and add upstream remote:

   ```sh
   git clone https://github.com/<your username>/ripple-go.git
   cd ripple-go
   git remote add upstream https://github.com/Tap30/ripple-go.git
   ```

3. Synchronize your local `main` branch with the upstream one:

   ```sh
   git checkout main
   git pull upstream main
   ```

4. Install the dependencies:

   ```sh
   go mod download
   ```

5. Create a new topic branch:

   ```sh
   git switch -c my-topic-branch
   ```

6. Make changes, commit and push to your fork:

   ```sh
   git push -u origin HEAD
   ```

7. Go to [the repository](https://github.com/Tap30/ripple-go) and make a Pull
   Request.

The core team is monitoring for Pull Requests. We will review your Pull Request
and either merge it, request changes to it, or close it with an explanation.

## Documentation

- [Design and API Contract](https://github.com/Tap30/ripple/blob/main/DESIGN_AND_CONTRACTS.md) -
  The framework-agnostic design principles, architecture, and API contract for
  every Ripple SDK.
- [Event Specs](https://github.com/Tap30/ripple/blob/main/EVENT_SPECS.md) - The
  typed events and shared payload types.
- [Security](https://github.com/Tap30/ripple/blob/main/guides/SECURITY.md)
- [Disaster Recovery](https://github.com/Tap30/ripple/blob/main/guides/DISASTER_RECOVERY.md)
- [Performance Tuning](https://github.com/Tap30/ripple/blob/main/guides/PERFORMANCE_TUNING.md)

## Development Workflow

### Project Structure

For a comprehensive understanding of the project architecture, features, and
design principles, see the
[Agent Documentation](https://github.com/Tap30/ripple-go/blob/main/AGENTS.md).

### Running the Playground

Start the playground server to test the SDK:

```sh
cd playground
make server
```

In another terminal, run the client:

```sh
cd playground
make client
```

This allows you to test the SDK functionality with a local server.

### Building

Build the project:

```sh
go build ./...
```

### Testing

Run all tests:

```sh
go test ./...
```

Run tests with coverage, including the 100% gate used by CI:

```sh
make test-cover-check
```

Coverage must stay at 100%. Any exclusion must be justified inline and reviewed.

Run tests in verbose mode:

```sh
go test -v ./...
```

### Linting and Formatting

Format code:

```sh
gofmt -w .
```

Run static analysis:

```sh
go vet ./...
```

If you have golangci-lint installed:

```sh
golangci-lint run
```

### Cleaning

Clean build artifacts:

```sh
go clean ./...
```

Clean module cache:

```sh
go clean -modcache
```

### Coding style

Please follow the coding style of the project. We use `gofmt` for formatting
and `go vet` for static analysis. Follow standard Go conventions:

- Use `gofmt` to format your code
- Follow effective Go guidelines
- Use meaningful variable and function names
- Add comments for exported functions and types
- Keep functions small and focused

### Git Commit Messages

- Use the present tense ("Add feature" not "Added feature")
- Use the imperative mood ("Move cursor to..." not "Moves cursor to...")
- Limit the first line to 72 characters or less
- Reference issues and pull requests liberally after the first line
- Please use the following commit message conventions for consistent and
  informative commit history:
  - **feat**: A new feature
  - **fix**: A bug fix
  - **docs**: Documentation only changes
  - **style**: Changes that do not affect the meaning of the code (white-space,
    formatting, missing semi-colons, etc)
  - **refactor**: A code change that neither fixes a bug nor adds a feature
  - **perf**: A code change that improves performance
  - **test**: Adding missing or correcting existing tests
  - **build**: Changes that affect the build system or external dependencies
    (example scopes: gulp, broccoli, npm)
  - **ci**: Changes to our CI configuration files and scripts (example scopes:
    Travis, Circle, BrowserStack, SauceLabs)
  - **chore**: Other changes that don't modify src or test files
  - **revert**: Reverts a previous commit

## License

By contributing your code to the `Tap30/*` GitHub repositories, you agree to
license your contribution under the
[MIT license](https://github.com/Tap30/ripple-go/blob/main/LICENSE).
## Release Process

### Automated Semantic Versioning

This project uses [go-semantic-release](https://github.com/go-semantic-release/semantic-release) for fully automated version management and package publishing based on [Conventional Commits](https://www.conventionalcommits.org/).

#### Commit Message Format

Follow the Conventional Commits specification:

```bash
<type>[optional scope]: <description>

[optional body]

[optional footer(s)]
```

**Types that trigger releases:**
- `feat`: A new feature (→ minor version bump)
- `fix`: A bug fix (→ patch version bump)
- `feat!` or `fix!`: Breaking change (→ major version bump)

**Types that DON'T trigger releases:**
- `chore`: Maintenance tasks
- `docs`: Documentation changes
- `ci`: CI/CD changes
- `test`: Adding or updating tests
- `refactor`: Code refactoring without feature changes

#### Examples

```bash
# Patch release (0.1.0 → 0.1.1)
git commit -m "fix: resolve memory leak in dispatcher"

# Minor release (0.1.1 → 0.2.0)
git commit -m "feat: add NoOpStorageAdapter for optional persistence"

# Major release (0.2.0 → 1.0.0)
git commit -m "feat!: change EventMetadata from struct to map[string]any"

# No release
git commit -m "docs: update README with new examples"
git commit -m "chore: update dependencies"
```

#### Release Workflow

1. **Create feature branch**: `git checkout -b feat/new-feature`
2. **Make changes** with proper commit messages
3. **Create Pull Request** to `main` branch
4. **PR gets reviewed** and merged
5. **Automatic release**: go-semantic-release analyzes commits and creates release if needed

#### What Happens Automatically

When commits are pushed to `main`:
- ✅ Analyzes commit messages since last release
- ✅ Determines next version number (semver)
- ✅ Updates `version.go` with new version
- ✅ Generates changelog from commit messages
- ✅ Creates Git tag (e.g., `v1.2.3`)
- ✅ Creates GitHub release with notes
- ✅ Runs GoReleaser to build and publish binaries

#### Development Commands

```bash
# Run all CI checks (same as GitHub Actions)
make check

# Test release configuration locally
make release-test

# Manual release (only use in emergencies)
make release
```
