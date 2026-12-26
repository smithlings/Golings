Customers complain that the site hides equally good offers. From next
month the three lists show every offer that ties for best, not only the
first. The new functions are CheapestRooms, ShortestFlights and
EarliestTrains. Each returns the tied items in list order, and nothing for
an empty list:

    CheapestRooms([single 65.00, double 90.00, attic 65.00])
        ->  [single 65.00, attic 65.00]

The three single-winner functions stay as they are.
