-- Two floats are moved as one vector with the buffer library's pair accessors.
local b = buffer.create(8)
local lib = buffer :: any
lib.writevectorf32x2(b, 0, vector.create(1, 2, 0))
local v = lib.readvectorf32x2(b, 0)
assert(v.x == 1 and v.y == 2, "vector round trip")
