// Package yourapp is the reference application: a composition root that wires
// collaborators with compile-time dependency injection and runs them.
//
// [Build] is the only public entry point. It applies options, validates the
// collected parameters, then hands them to the wire-generated injector. The
// resulting [App] owns a set of background jobs; [App.Run] starts them in
// parallel and blocks until they finish or the context is cancelled.
package yourapp
