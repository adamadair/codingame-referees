using System;
using System.IO;
using System.Text;

// Prints what .NET (as run by mono) does with the inputs the dotnet package
// reproduces:
//
//   seed <s>                     then, from new Random(s):
//   next <5 values of Next()>
//   nextn <Next(30) and Next(20), 10 times each, then Next(1), Next(0)>
//   double <3 values of NextDouble(), as raw bits in hex>
//
// and, for each hex-encoded UTF-8 line of inputs.txt:
//
//   case <n>
//   int <value> | int error
//   upper <hex of ToUpper()>
//   split <count> <hex parts of Split()>
//
// Run with LANG=en_US.UTF-8 so mono uses the en-US culture.
public class Gen
{
	static string Hex(string s)
	{
		StringBuilder sb = new StringBuilder("x");
		foreach (byte b in new UTF8Encoding(false).GetBytes(s))
			sb.Append(b.ToString("x2"));
		return sb.ToString();
	}

	public static void Main(string[] args)
	{
		TextWriter o = new StreamWriter(Console.OpenStandardOutput(), new UTF8Encoding(false));
		int[] seeds = { 0, 1, 42, 1000, 161803398, 161803399, 2147483647, 123456789, 987654321, 2 };
		foreach (int s in seeds) {
			Random r = new Random(s);
			o.WriteLine("seed " + s);
			StringBuilder sb = new StringBuilder("next");
			for (int i = 0; i < 5; i++) sb.Append(" " + r.Next());
			o.WriteLine(sb);
			sb = new StringBuilder("nextn");
			for (int i = 0; i < 10; i++) sb.Append(" " + r.Next(30) + " " + r.Next(20));
			sb.Append(" " + r.Next(1) + " " + r.Next(0));
			o.WriteLine(sb);
			sb = new StringBuilder("double");
			for (int i = 0; i < 3; i++) sb.Append(" " + BitConverter.DoubleToInt64Bits(r.NextDouble()).ToString("x16"));
			o.WriteLine(sb);
		}

		string[] lines = File.ReadAllLines(args[0]);
		for (int i = 0; i < lines.Length; i++) {
			string h = lines[i].Trim();
			byte[] b = new byte[h.Length / 2];
			for (int j = 0; j < b.Length; j++) b[j] = Convert.ToByte(h.Substring(2 * j, 2), 16);
			string input = new UTF8Encoding(false).GetString(b);
			o.WriteLine("case " + i);
			try { o.WriteLine("int " + int.Parse(input)); } catch (Exception) { o.WriteLine("int error"); }
			o.WriteLine("upper " + Hex(input.ToUpper()));
			string[] parts = input.Split();
			StringBuilder sp = new StringBuilder("split " + parts.Length);
			foreach (string part in parts) sp.Append(" " + Hex(part));
			o.WriteLine(sp);
		}
		o.Flush();
	}
}
