# Sightings

`GET /sightings?region=Northshore` answers with one page of sightings, the oldest first:

```json
{
  "sightings": [
    {"id": 5120, "species": "Little Egret", "count": 3},
    {"id": 5122, "species": "Common Crane", "count": 41}
  ],
  "next": "MjAy+Ni0x/MQ=="
}
```

For the page after it, send the same request with `cursor` added, and the text of `next`
as its value. Send `region` with every page.

- `next` is `null` on the last page, and only there.
- The text of `next` has no meaning for you, and it can hold any character.
- We cut the pages first and take out the secret nests after that. A page can be shorter
  than the others, or empty.
- `sightings` is always a list, also on an empty page.
