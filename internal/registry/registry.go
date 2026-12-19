package registry

type key struct {
	year int
	day  int
}

type registry struct {
	solvers map[key]Solver
}

func NewRegistry() Registry {
	return &registry{
		solvers: make(map[key]Solver),
	}
}

func (r *registry) Register(year int, day int, solver Solver) error {
	if solver == nil {
		return &RegistrationError{Year: year, Day: day, Err: ErrNilSolver}
	}
	if r.solvers == nil {
		r.solvers = make(map[key]Solver)
	}

	key := key{year, day}

	if _, exists := r.solvers[key]; exists {
		return &RegistrationError{Year: year, Day: day, Err: ErrSolverAlreadyRegistered}
	}

	r.solvers[key] = solver
	return nil
}

func (r *registry) GetSolver(year int, day int) (Solver, bool) {
	solver, ok := r.solvers[key{year, day}]
	return solver, ok
}
