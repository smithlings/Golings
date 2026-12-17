05_slices/03_append_aliasing

Build appends each recipient's own entry to the shared slice. When the shared
slice has spare capacity, every append writes into the same backing array,
so the payloads, which are only encoded to JSON later, all end with the last
recipient's entry. Clipping the shared slice makes each append copy.
