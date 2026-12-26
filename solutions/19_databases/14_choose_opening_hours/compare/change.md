The start page gets a button "Open now":

    // OpenAt returns the names of all pharmacies that are open on that day at that
    // time, such as 23:15, in the order of the alphabet.
    func (s *Store) OpenAt(ctx context.Context, day time.Weekday, clock string) ([]string, error)

- A Span whose Closes is not after its Opens ends on the next day. Friday 22:00 to
  06:00 is open on Saturday at 05:59, and closed at 06:00.
- 00:00 to 00:00 is the whole day.
- At lunch a pharmacy is closed.
