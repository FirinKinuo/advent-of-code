<h2>--- Day 8: Word Pass ---</h2><p>This mountain pass is the only entrance to a large underground <em>neutrino</em> <a href="https://en.wikipedia.org/wiki/Neutrino_detector" target="_blank">collector</a>, and so the Elves made sure to put a dedicated train station here for easy neutrino transportation.</p>
<p>To access the facility, you need to know a special word which acts as the password for the pass. The pass password word used to be too easy to guess, so now the Elves instead generate it <span title="I had no idea an algorithm could provide negative bits of security.">anticryptographically</span> from a <em>seed</em> and some <em>parameters</em> (your puzzle input). Once generated, you can pass the pass password word challenge by passing the pass password word to the pass facility warden.</p>
<p>The <em>seed</em> is a small string of letters that act as the starting point for the string extension algorithm. The algorithm lets you generate a much longer string of letters from the seed. The <em>parameters</em> tell you which letters in the much longer string are the actual password.</p>
<p>The algorithm extends the seed into a much longer string over a series of <em>steps</em>. Each step takes the string from the previous step as input and produces a new, longer string. (On step 1, there is no previous step, and so its input is the seed.)</p>
<p>On each step N (starting with N=1), find the N letters that start from the Nth letter in the string, and copy those letters <em>in the reverse order</em> to the end of the string. So, step 1 would use just the first letter of the string, step 2 would use the 2 letters starting with the 2nd letter in the string, step 3 would use the 3 letters starting with the 3rd letter in the string, and so on.</p>
<p>For example, suppose you had the following situation:</p>
<pre><code>Seed: abcde
Password start: 60
Password length: 8
</code></pre>
<p>First, use the algorithm to extend the seed until it is long enough to contain the password. In this diagram, <code>^</code> points at the letters that are about to be copied, and <code>v</code> points at where those letters ended up (<em>in reverse order</em>) after that step completed:</p>
<pre><code>Step 1:
abcde
^    v
abcdea

Step 2:
abcdea
 ^^   vv
abcdeacb

Step 3:
abcdeacb
  ^^^   vvv
abcdeacbedc

Step 4:
abcdeacbedc
   ^^^^    vvvv
abcdeacbedccaed

Step 5:
abcdeacbedccaed
    ^^^^^      vvvvv
abcdeacbedccaedebcae

Step 6:
abcdeacbedccaedebcae
     ^^^^^^         vvvvvv
abcdeacbedccaedebcaecdebca

Step 7:
abcdeacbedccaedebcaecdebca
      ^^^^^^^             vvvvvvv
abcdeacbedccaedebcaecdebcaaccdebc

Step 8:
abcdeacbedccaedebcaecdebcaaccdebc
       ^^^^^^^^                  vvvvvvvv
abcdeacbedccaedebcaecdebcaaccdebcdeaccdeb

Step 9:
abcdeacbedccaedebcaecdebcaaccdebcdeaccdeb
        ^^^^^^^^^                        vvvvvvvvv
abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccde

Step 10:
abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccde
         ^^^^^^^^^^                               vvvvvvvvvv
abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccd

Step 11:
abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccd
          ^^^^^^^^^^^                                       vvvvvvvvvvv
abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccdceacbedeacc
</code></pre>
<p>Once the string is long enough to contain the password, it can be read from the string based on the &#34;Password start&#34; and &#34;Password length&#34; parameters:</p>
<pre><code>Password starting at 60th letter, 8 letters long:
abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccdceacbedeacc
                                                           ^^^^^^^^
</code></pre>
<p>So, in this example, the password is <code><em>dceacbed</em></code>.</p>
<p>Using the seed, password start, and password length given to you by the Elves, <em>what is the password?</em></p>
<h2 id="part2">--- Part Two ---</h2><p>The pass facility warden says the pass password word does not pass. The Elves look worried for a moment, but then realize they forgot to tell you about a recent change to the security protocol:</p>
<p>You need to add <code>100000000000000</code> to the &#34;Password start&#34; value.</p>
<p>So, using the same example as before:</p>
<pre><code>Seed: abcde
Password start: 60
Password length: 8
</code></pre>
<p>The actual password start value you would need to use in this example is <code>100000000000060</code>. After running the string extension algorithm a bit longer, you can find the correct password in the extended string by looking at the 8 letters starting with the 100000000000060th letter: <code><em>edebcaac</em></code>.</p>
<p>Add <code>100000000000000</code> to your password start. <em>What is the new password?</em></p>

```
=========
Problem #1
Result: kqrbhfpvqrpfkqrb
Time: 1.132µs
=========
Problem #2
Result: bhffprqvpbhqkfqv
Time: 2.094µs
=========
```