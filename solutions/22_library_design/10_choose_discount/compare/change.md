Shoppers can now leave a cart and come back a week later, so carts are
saved to the database as JSON and loaded again. The format is fixed,
because the old system has already stored carts in it:

    {"unit":500,"qty":6,"discounts":[{"kind":"percent","n":10},{"kind":"buyget","n":3}]}

- json.Marshal of a Cart writes this form, with kinds "percent", "fixed"
  and "buyget" and the number each one was built with.
- json.Unmarshal of it gives back a Cart whose Total is the same.
- A kind the package does not know is an error that names the kind.
