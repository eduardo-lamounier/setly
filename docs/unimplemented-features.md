# Unimplemented features

This document describes language features that are not yet supported by the Setly interpreter.

The features are listed in order of priority. Their descriptions and examples represent the intended behavior, although some design details may change during implementation.

## 1. Add support for the modulus operator

The `%` should work like in most languages. The following code should print `1`:

```setly
print(10 % 3)
```

When some of the sides is negative, the sign of the result should be the one of the left side, so:

```setly
print(-10 % +3)  @ prints -1
print(-10 % -3) @ prints -1
print(+10 % -3)  @ prints +1
```

## 2. Compound assignment

The operators `+=`, `-=`, `*=`, `/=`, `%=` should be syntax sugar for these operations, respectively:

```setly
x = x + y @ corresponds to x += y

x = x - y @ corresponds to x -= y

x = x * y @ corresponds to x *= y

x = x / y @ corresponds to x /= y

x = x % y @ corresponds to x %= y
```

Though, `x` should be evaluated **only once**, this is important in cases like this:

```setly
get_obj().val += 42
```

`get_obj()` should not be called twice, only once.

## 3. References

The `ref` keyword should work similarly to C#. In this example, the function
would receive `x` by reference, so this code would print `2`.

```setly
func increment(x: ref number) {
  x = x + 1
}

let x = 1
increment(x)

print(x)
```

## 4. Optional parameters

It should be possible to assign a default value to the last parameters in a function's signature, so that it'll be assigned to them if no corresponding argument is passed.

```setly
func f(x: number = 0) {
  print(x)
}

f(10) @ prints 10
f()   @ prints 0 (default value)
```

Notice this also means that a parameter `x: number = 0` can have its type inferred, so `: number` is optional.

This is invalid, since optional parameters should be the last:

```setly
func f(x=false, y: number) {
  @ ...
}
```

## 5. Methods

Methods are functions declared for a type, in the following example, the method `greet` is defined for the type `Name`:

```setly
type Name = string

func Name:greet() {
  let name = self :: string
  print("Hello, I'm "+name+"!")
}

let n  = "Eduardo"   :: Name
let n' = "Lamounier" :: Name

n:greet()
n':greet()
```

`self` would be implicitly passed by reference to the method.

This code prints `Hello, I'm Eduardo!` and `Hello, I'm Lamounier!` in the next line.

Methods only work for an object of the type.

## 6. Records

Records would be like tuples, but with named fields:

```setly
type User = record {
  name: string,
  id:   number,
}

let u = User{
  name: "Eduardo",
  id:   123,
}

print("name: "+u.name)
print("id: "+tostr(u.id))
```

Notice you use the `.` operator to access a field in a record.

## 7. Lists

Lists are a collection of values of same types which can have an indetermined amount of values added at runtime. They're 0-indexed.

```setly
let nums: [number] = [10, 20, 30]

@ Would print:
@ 0: 10
@ 1: 20 
@ 2: 30
for i, n in nums {
  print(tostr(i)+": "+tostr(n))
}

print("first element: "+tostr(nums[0]))

nums:add(40)       @ [10, 20, 30, 40]
nums:delete(1)     @ [10, 30, 40]
nums:insert(1, 20) @ [10, 20, 30, 40]
nums:clear()       @ []
```

There is a chance some features would need a modules system, a primary implementation of lists may be simple.

## 8. Associated functions

Unlike methods, these are functions that refer to the type itself and not to the object.

```setly
type User = record {
  name: string,
  id:   number,
}

let counter = 0

func User.new(name: string) -> User {
  counter += 1
  return User{
    name: name,
    id: counter,
  }
} 

let u = User.new("Eduardo")
```

Notice you can't do `u.new()`, since `new` uses `:` and not `.` which means `self` is not implicitly passed.

## 9. Function overloading

Functions with same names should be valid if they have different parameters:

```setly
func f(x: number) {
  print("x is a number.")
}

func f(s: string) {
  print("x is a strng.")
}

f(10)    @ prints "x is a number."
f("abc") @ prints "x is a string."
f(nil)   @ invalid (no overload of 'f' accepts a nil)
```

The implementation to call depends on the types inferred to the arguments.
