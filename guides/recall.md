# Recall exercises

An idea learned once and never met again fades. A recall exercise brings
back a mistake from an earlier chapter, at least three chapters back, in
the later chapter's setting. The learner is not told which idea it is:
working that out is the practice.

## The rules

- One per chapter from 08 to 26 in round one, as the chapter's last
  exercise (round two adds a second one in some chapters, see below), named
  `NN_recall_<setting>`. The setting names what the code does ("invoice",
  "worker"), never the idea it recalls.
- Chapter 27 has none, because its exercises move on every Go release.
- The header describes the code and its job, says that an idea from an
  earlier chapter is wrong in it, and ends with a `Done when:` line. It
  does not name the idea, the chapter or the fix.
- The bug is the recalled idea, in the chapter's own domain: a nil map in
  a database layer, not a nil map in a map exercise. The rest of the code
  is correct and uses the current chapter's tools.
- `PREDICT.md` asks "## Which idea from an earlier chapter do you think
  this is?" and "## Where in the code?". The runner runs no test until
  both are answered.
- `solutions/<path>/RECALL.md` names the recalled exercise and explains in
  a few lines how it showed up here. The runner prints it once the tests
  pass. It is not in `exercises/`, so the learner cannot read it first
  without going looking.
- Test messages say what happened, not which idea it is.

## The plan

Each row is an idea that real Go code gets wrong, spread so that the gap
between learning and recall grows through the course.

| Chapter            | Recalls                        |
|--------------------|--------------------------------|
| 08_json            | 05_slices/03_append_aliasing   |
| 09_interfaces      | 03_loops/03_range_string       |
| 10_errors          | 07_maps/02_nil_map             |
| 11_generics        | 05_slices/08_nil_vs_empty      |
| 12_goroutines      | 04_functions/06_defer          |
| 13_channels        | 10_errors/05_handle_once       |
| 14_testing         | 07_maps/04_sorted_keys         |
| 15_packages_modules| 01_basics/03_constants_iota    |
| 16_project_layout  | 06_structs/02_shallow_copy     |
| 17_http_client     | 10_errors/03_sentinel_errors   |
| 18_http_server     | 12_goroutines/02_mutex         |
| 19_databases       | 10_errors/09_close_errors      |
| 20_stdlib_modern   | 07_maps/01_comma_ok            |
| 21_ecosystem       | 13_channels/06_goroutine_leak  |
| 22_library_design  | 06_structs/03_pointer_receivers|
| 23_web_app         | 08_json/02_unexported_fields   |
| 24_idioms          | 05_slices/06_sort_func         |
| 25_instinct        | 09_interfaces/06_nil_interface |
| 26_tooling         | 02_decisions/01_if_init        |

`go run ./cmd/golings verify shipped` and `verify solutions` cover recall
exercises like any other. Update this table when one is added or moved.

## Round 2

Round one asks whether the learner can use an idea again. Round two asks
whether it stuck. Each exercise recalls an idea that round one did not
use, in a chapter later than round one's recalls of that period, and gives
less help:

- the header states the symptom ("the list starts with blank titles"), not
  that an earlier idea is wrong, and it names no idea or chapter;
- the first hint names the symptom only, like round one;
- the code is in a different domain from the original exercise and fails
  in a different shape (a handler instead of a function, a database call
  instead of a slice literal);
- it is named `NN_recall_<setting>` and takes the last number of its
  chapter, after round one's recall, so the chapter still ends with a
  recall exercise. The `RECALL.md` names the original exercise.

| Chapter            | Recalls                         | Setting                         |
|--------------------|---------------------------------|---------------------------------|
| 12_goroutines      | 05_slices/04_copy_clone         | 08_recall_roster                |
| 14_testing         | 01_basics/06_conversions        | 10_recall_pass_rate             |
| 16_project_layout  | 07_maps/08_clone_overrides      | 08_recall_settings              |
| 18_http_server     | 10_errors/07_join_errors        | 10_recall_signup_check          |
| 19_databases       | 05_slices/02_make_capacity      | 10_recall_course_titles         |
| 21_ecosystem       | 01_basics/05_strings_runes      | 08_recall_banner_preview        |
| 23_web_app         | 12_goroutines/04_once           | 13_recall_landing_page          |
| 24_idioms          | 03_loops/04_labels              | 15_recall_command_script        |

The numbers are the ones taken when the round was added. If a judging
exercise is later inserted before a recall directory, renumber the
directory in both `exercises/` and `solutions/`.
