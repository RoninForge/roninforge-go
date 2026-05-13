---
name: go-error-wrap
description: "Convert plain or %v-formatted errors to wrapped errors with %w. Replace == sentinel comparisons with errors.Is. Replace concrete-type checks with errors.As. Define sentinel errors and typed error structs where useful."
---

# Wrap Go Errors

## When to Use

When refactoring a codebase whose error handling does not preserve the chain, or when adding error handling to new code and you want to do it right the first time.

## Instructions

1. Scan for `fmt.Errorf("...: %v", err)` and convert each to `%w`:

   ```go
   // before
   return fmt.Errorf("load user: %v", err)
   // after
   return fmt.Errorf("load user: %w", err)
   ```

2. Scan for `err == X` (where X is an exported error) and convert to `errors.Is`:

   ```go
   // before
   if err == sql.ErrNoRows { ... }
   // after
   if errors.Is(err, sql.ErrNoRows) { ... }
   ```

3. Scan for type assertions on errors and convert to `errors.As`:

   ```go
   // before
   if pe, ok := err.(*os.PathError); ok { ... }
   // after
   var pe *os.PathError
   if errors.As(err, &pe) { ... }
   ```

4. Define sentinel errors where callers must distinguish. Place them at the top of the package file:

   ```go
   var (
       ErrNotFound      = errors.New("not found")
       ErrAlreadyExists = errors.New("already exists")
   )
   ```

5. For richer errors, define a struct with `Error()` and optionally `Unwrap()`:

   ```go
   type ValidationError struct {
       Field   string
       Message string
   }
   func (e *ValidationError) Error() string {
       return fmt.Sprintf("%s: %s", e.Field, e.Message)
   }
   ```

6. For aggregating multiple errors (batch processing, multi-file validation, parallel work), use `errors.Join`:

   ```go
   var errs []error
   for _, item := range items {
       if err := process(item); err != nil {
           errs = append(errs, fmt.Errorf("%s: %w", item.ID, err))
       }
   }
   return errors.Join(errs...)
   ```

7. Wrap at boundaries (package edge, layer transition), not at every layer. Each wrap should add meaningful context.

8. Never wrap `context.Canceled` as an error in HTTP handlers. Treat it as a no-op return.

   ```go
   if errors.Is(err, context.Canceled) { return }
   ```

9. After conversion, run `go vet ./...` and `staticcheck ./...`. Confirm tests still pass.

10. Replace `panic(err)` calls with a returned error unless the error truly indicates an impossible program state.
