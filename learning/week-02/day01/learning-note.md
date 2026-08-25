# Week 2 - Day 1 Learning Note

## What I learned

* Read a JSON file using `os.ReadFile()`.
* Convert JSON data into Go structs using `json.Unmarshal()`.
* Use a `map[string]bool` to remove duplicate hostnames.
* Use `sort.Strings()` to sort hostnames alphabetically.

## AI-assisted lines I understood

* `os.ReadFile()` reads the JSON file.
* `json.Unmarshal()` converts JSON into Go data.
* `map[string]bool` stores unique hostnames.
* `sort.Strings()` sorts the hostname list.

## Value vs Reference

* A value variable stores its own data.
* A reference (pointer, map, slice) refers to shared underlying data.
* `map` is a reference type, so updates affect the same map.

