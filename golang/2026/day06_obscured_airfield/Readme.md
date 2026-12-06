<h2>--- Day 6: Obscured Airfield ---</h2><p>Visibility from the storms is so bad that you don&#39;t even notice the towering <a href="https://en.wikipedia.org/wiki/Air_traffic_control#Airport_traffic_control_tower" target="_blank">control tower</a> until you&#39;re almost right next to it. Although there haven&#39;t been any planes in or out recently, an entire delivery of <em>pixie dust</em> is still here from one of the last planes that made it in. Since it&#39;s not a very safe substance to handle, the Elves shoo you away while they transfer it to the train.</p>
<p>Because no planes are flying, the airfield staff are taking this opportunity to install a completely new airfield lighting system. The lighting system is a <em>large, square grid of lights</em>; each light is connected to the orthogonally (<span title="Yep, still dishonorable.">not diagonally</span>) adjacent lights by <em>wires</em>.</p>
<p>There&#39;s just one problem: the lighting system is currently <em>all tangled up</em>, and the Elves are having trouble untangling it. Fortunately, it comes with an <em>instruction manual</em> (your puzzle input) which describes <em>which lights are connected</em> to which other lights.</p>
<p>For example, suppose you had the following instruction manual:</p>
<pre><code>7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
</code></pre>
<p>Each line of text contains the ID of a light, a dash, and then a comma-separated list of other light IDs that the first light is connected to. So, the line <code>7-8</code> means &#34;light <code>7</code> is connected to light <code>8</code>&#34;, while the line <code>5-7,6,2</code> means &#34;light <code>5</code> is connected to light <code>7</code>, light <code>6</code>, and light <code>2</code>&#34; (but says nothing about whether lights <code>7</code>, <code>6</code>, or <code>2</code> are connected with each other). Connections aren&#39;t directional; <code>1-2</code> means the same thing as <code>2-1</code>.</p>
<p>Visually, the above example unfolds into the following shape:</p>
<pre><code>4--9--2
|  |  |
1--<em>6</em>--5
|  |  |
3--8--7
</code></pre>
<p>To begin, the Elves would like to know the ID of the light which is <em>exactly in the middle of the grid</em>. In the above example, the ID of the light in the middle of the grid is <code><em>6</em></code>.</p>
<p>Analyze the wire connections described in the instruction manual. <em>What is the ID of the light which is exactly in the middle of the grid?</em></p>
<h2 id="part2">--- Part Two ---</h2><p>Based on your analysis, the Elves start to untangle the giant grid of lights and wires. Directly connected lights are all the same distance apart, and the wires neatly form squares with lights at the corners. However, they quickly realize a new problem: they don&#39;t know the correct orientation for the grid!</p>
<p>Fortunately, the lighting system also comes with a method that can be used to set up the grid in exactly the correct orientation by putting the lights with IDs <code>1</code>, <code>2</code>, and <code>3</code> at specific <a href="https://en.wikipedia.org/wiki/Cartesian_coordinate_system" target="_blank">coordinates</a>:</p>
<ul>
<li>The light with ID <code>1</code> goes at coordinates <code>47,30</code>.</li>
<li>The light with ID <code>2</code> goes at coordinates <code>29,59</code>.</li>
<li>The light with ID <code>3</code> goes at coordinates <code>56,35</code>.</li>
</ul>
<p>After flipping and rotating the grid appropriately to line up those lights at the necessary positions, the lighting system is correctly oriented.</p>
<p>In the above example, if you were to instead place the light with ID <code>1</code> at <code>11,20</code>, place the light with ID <code>2</code> at <code>10,22</code>, and place the light with ID <code>3</code> at <code>12,20</code>, then the light with ID <code>7</code> would end up at coordinates <code><em>12,22</em></code>. (This example uses much smaller coordinates for light IDs <code>1</code>, <code>2</code>, and <code>3</code> because it unfolds into a much smaller shape than your actual input. Your actual input should use the three coordinates in the list above.)</p>
<p>Once the lighting system is correctly positioned, <em>what are the coordinates of the light with ID <code>2026</code>?</em></p>

```
=========
Problem #1
Result: 246
Time: 826.54µs
=========
Problem #2
Result: 46,38
Time: 798.869µs
=========
```