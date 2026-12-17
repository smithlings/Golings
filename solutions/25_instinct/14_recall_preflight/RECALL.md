09_interfaces/06_nil_interface

Check kept its problems in a *Problems that stayed nil when everything was fine, then returned it as an error. The interface held a type, so err != nil was true for a valid config and the service refused to start. Returning a literal nil in that case fixed it.
