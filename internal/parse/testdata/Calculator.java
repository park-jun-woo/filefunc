package com.example.foo;

import java.util.List;

public class Calculator {
    private static final int MAX = 100;
    private int total;

    public Calculator(int start) {
        total = start;
    }

    public int add(int a, int b) {
        int sum = a + b;
        for (int i = 0; i < a; i++) {
            sum += helper(i);
        }
        return sum;
    }

    private int helper(int x) {
        return x * 2;
    }
}

interface Shape {
    double area();
}
