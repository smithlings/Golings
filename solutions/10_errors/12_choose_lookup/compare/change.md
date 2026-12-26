The gateway learns two more answers. A service marked Deprecated is
refused with ErrDeprecated, and one marked Blocked (a region or contract
rule) is refused with ErrBlocked. Both are new exported errors. The checks
run after the ones that exist: unknown, then disabled, then blocked, then
deprecated. Messages still name the service, and errors.Is works through
the gateway's own wrapping.
