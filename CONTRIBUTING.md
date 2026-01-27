# CONTRIBUTING.md

Thank you for considering contributing to the SAWAA Backend! This document provides guidelines and instructions for contributing.

## Code of Conduct

- Be respectful and inclusive
- Focus on constructive feedback
- Help create a welcoming environment

## Getting Started

1. **Fork the repository** on GitHub
2. **Clone your fork** locally:
   ```bash
   git clone https://github.com/YOUR_USERNAME/backend.git
   cd backend
   ```
3. **Set up the development environment**:
   ```bash
   docker-compose up -d
   make migrate-up
   ```

## Development Workflow

### 1. Create a Branch

Create a descriptive branch name:
```bash
git checkout -b feature/add-payment-method
git checkout -b fix/order-status-bug
git checkout -b docs/update-api-guide
```

### 2. Make Your Changes

- Follow the existing code style
- Write clear, descriptive commit messages
- Add tests for new functionality
- Update documentation as needed

### 3. Code Style

This project follows standard Go conventions:

- Run `gofmt` before committing:
  ```bash
  gofmt -w .
  ```
- Run linter:
  ```bash
  make lint
  ```
- Follow [Effective Go](https://go.dev/doc/effective_go) guidelines

### 4. Testing

- Write tests for new code
- Ensure all tests pass:
  ```bash
  make test
  ```
- Check test coverage:
  ```bash
  go test -cover ./...
  ```

### 5. Commit Your Changes

Write clear commit messages:
```bash
git commit -m "feat: add PayPal payment integration"
git commit -m "fix: resolve order expiration bug"
git commit -m "docs: update API documentation"
```

**Commit Message Format:**
- `feat:` - New feature
- `fix:` - Bug fix
- `docs:` - Documentation changes
- `refactor:` - Code refactoring
- `test:` - Adding/updating tests
- `chore:` - Maintenance tasks

### 6. Push and Create PR

```bash
git push origin feature/add-payment-method
```

Then create a Pull Request on GitHub with:
- Clear title and description
- Reference related issues
- Screenshots (if UI changes)
- Test results

## Project Structure

Follow Clean Architecture principles:

```
internal/
├── domain/          # Core business logic (entities, interfaces)
├── application/     # Use cases and business rules
├── adapters/        # External integrations (DB, S3, SMTP)
└── infrastructure/  # HTTP handlers, config, scheduler
```

**Key Principles:**
- Domain layer has NO external dependencies
- Application layer depends only on domain
- Adapters implement domain interfaces
- Infrastructure orchestrates everything

## Pull Request Review Process

1. **Automated Checks**: CI/CD runs tests and linting
2. **Code Review**: Maintainers review your code
3. **Feedback**: Address any requested changes
4. **Approval**: Once approved, PR will be merged

## Areas for Contribution

### High Priority
- [ ] Add more payment gateways (Stripe, PayPal)
- [ ] Implement SMS notifications
- [ ] Add real-time WebSocket support for chat
- [ ] Improve error messages and validation

### Medium Priority
- [ ] Add GraphQL API support
- [ ] Implement caching layer (Redis)
- [ ] Add more comprehensive e2e tests
- [ ] Performance optimization

### Documentation
- [ ] API usage examples
- [ ] Video tutorials
- [ ] Architecture deep-dives
- [ ] Deployment guides for various platforms

## Questions?

- **Issues**: Open a GitHub issue for bugs or feature requests
- **Discussions**: Use GitHub Discussions for questions
- **Email**: contact@sawaa.com for security issues

## License

By contributing, you agree that your contributions will be licensed under the project's MIT License.
