use std::collections::HashMap;

const MAX: i32 = 100;

struct Calculator {
    total: i32,
}

impl Calculator {
    fn new(start: i32) -> Self {
        Calculator { total: start }
    }

    fn add(&self, a: i32, b: i32) -> i32 {
        let mut sum = a + b;
        for i in 0..a {
            sum += helper(i);
        }
        sum
    }
}

fn helper(x: i32) -> i32 {
    x * 2
}
