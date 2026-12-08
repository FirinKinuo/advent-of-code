<h2>--- Day 7: Lava Flows ---</h2><p>The Elves bring the train to a stop at the base of a large volcano. An entire barrel of <em>quantum uncertainty</em> has been buried here under the ash and volcanic rock for security reasons.</p>
<p>For additional security reasons (and definitely not just because the Elf responsible for bringing the shovel forgot to bring the shovel), the Elves didn&#39;t bring the shovel.</p>
<p>Fortunately, there is an emergency backup shovel nearby, which can be found by following the very convenient emergency backup shovel <em>location instructions</em> (your puzzle input) that one of the Elves keeps taped to the inside of his hat at all times.</p>
<p>The location instructions describe a set of 2D <em>locations</em>, each named by a unique sequence of capital letters. The locations are described in the following ways:</p>
<ul>
<li><em><code>X is at 123,456</code></em> means that location <code>X</code> is at coordinates <code>123,456</code>.</li>
<li><em><code>Y is -2,+8 from X</code></em> means that location <code>Y</code>&#39;s coordinates can be found by starting at location <code>X</code> and then going <code>-2,+8</code> from there. (So, if <code>X</code> were at <code>123,456</code>, then <code>Y</code> would be at <code>121,464</code>.)</li>
<li><em><code>Z is between X and Y</code></em> means that location <code>Z</code> is <em>exactly halfway between</em> locations <code>X</code> and <code>Y</code>. (So, if <code>X</code> were at <code>123,456</code> and <code>Y</code> were at <code>121,464</code>, then <code>Z</code> would be at <code>122,460</code>.)</li>
</ul>
<p>For example:</p>
<pre><code>A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B
</code></pre>
<p>You can find the <code>SHOVEL</code> by following the instructions as necessary:</p>
<ul>
<li><code>SHOVEL</code> is between <code>F</code> and <code>C</code>. <code>F</code> is at <code>9960,13817</code>, but <code>C</code> is unknown.</li>
<li><code>C</code> is <code>-91,+60</code> from <code>D</code>, but the location of <code>D</code> is unknown.</li>
<li><code>D</code> is between <code>E</code> (at <code>10379,13888</code>) and <code>B</code> (unknown).</li>
<li><code>B</code> is <code>+17,-161</code> from <code>A</code> (which is at <code>10606,13707</code>). So, <code>B</code> must be at <code>10623,13546</code>.</li>
<li>Now that <code>B</code> and <code>E</code> are known, <code>D</code> must be exactly halfway between them at <code>10501,13717</code>.</li>
<li>That means <code>C</code> must be at <code>10410,13777</code> (<code>-91,+60</code> from <code>D</code>).</li>
<li>Since <code>SHOVEL</code> is exactly halfway between <code>F</code> (<code>9960,13817</code>) and <code>C</code>, <code>SHOVEL</code> must be at <code>10185,13797</code>.</li>
</ul>
<p>So, in this example, the <code>SHOVEL</code> is at <code><em>10185,13797</em></code>.</p>
<p>As he hands you the document from the inside of his hat, the Elf warns you to be careful; there are a lot of extra unrelated instructions in there for non-shovel things. <em>What are the coordinates of the <code>SHOVEL</code>?</em></p>
<h2 id="part2">--- Part Two ---</h2><p>The Elves excitedly locate the shovel under a pile of excellent <a href="https://en.wikipedia.org/wiki/Metamorphic_rock" target="_blank">metamorphic rocks</a>! Unfortunately, there&#39;s another problem.</p>
<p>As an even further layer of security, the Elves <em>also</em> don&#39;t actually know <span title="However, the Elves *do* know its momentum!">where</span> the barrel of quantum uncertainty was buried.</p>
<p>Fortunately, the Elf who gave you the instructions remembers one important detail: they buried it under a giant <code>X</code>.</p>
<p>Check your location instructions again. <em>What are the coordinates of the <code>X</code>?</em></p>

```
=========
Problem #1
Result: 19811,18879
Time: 4.098µs
=========
Problem #2
Result: 16335,17193
Time: 4.002722ms
=========
```