let numbers = [1; 2; 3; 4; 5; 6]


let doubled = List.map (fun x -> x * 2) numbers
printfn "Doubled: %A" doubled

let evens = List.filter (fun x -> x % 2 = 0) numbers
printfn "Evens: %A" evens

// (b) Sabhi numbers ka sum nikalna
let sum = List.fold (fun total x -> total + x) 0 numbers
printfn "Sum: %d" sum


let multiply x y = x * y
let triple = multiply 3
let result = List.map triple [1; 2; 3]
printfn "Tripled: %A" result

