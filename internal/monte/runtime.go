package monte

import "runtime"

// runtimeNumCPU returns the number of logical CPUs available to the process.
// Wrapped in a function so tests can verify the concurrency path.
func runtimeNumCPU() int {
	return runtime.NumCPU()
}
