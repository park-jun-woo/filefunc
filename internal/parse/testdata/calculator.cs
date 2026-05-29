namespace Foo.Bar;

using System;
using System.Collections.Generic;

public class Calculator
{
    private const int MAX = 100;
    private int total;

    public int Total { get => total; set => total = value; }

    public Calculator(int start)
    {
        total = start;
    }

    public int Add(int a, int b)
    {
        int sum = a + b;
        for (int i = 0; i < a; i++)
        {
            sum += Helper(i);
        }
        return sum;
    }

    private int Helper(int x)
    {
        int Inner(int y) { return y * 2; }
        return Inner(x);
    }
}

public interface IShape { double Area(); }
public struct Point { public int X; public int Y; }
public record Pair(int A, int B);
public enum Color { Red, Green }
