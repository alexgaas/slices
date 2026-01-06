# slices

Tiny but very useful utility _Go_ library to manipulate slices.

It can do:

- _contains_ (validate element exists on the slice) 
- _dedup_ (de-duplicate slice)
- _equal_ (validate slices on equality)
- _filter_ (filter / reduce based off the slice and function passed as matcher)
- _intersects_ (return intersection as a slice based off the two input slices)
- _join_ (joins elements of any slice into string with defined delimiter)
- _map_ (applies given function to every value of slice or mutate is like Map, but it prohibits type changes and modifies original slice)
- _reverse_ (reverses given slice)
- _shuffle_ (shuffles values in slice using given or pseudo-random source)

on the slice with generic type. Every function have minimal amount of code and highly modifiable for your demands. 
Tested with small amount of unit tests to provide simple examples of usage.

I bet you have most of them as just a code in your *_/util_* folder!