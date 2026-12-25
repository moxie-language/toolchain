package sys

var isRace int32 = 0

var StackGuardMultiplier int32 = 1 + isRace
