<h2>--- Day 5: Rhythmic Factory ---</h2><p>You exit the mountain pass and turn the corner to arrive at some kind of large manufacturing facility. Although the facility produces a vast assortment of useful components, what you&#39;re here for today is multiple large tanks of <span title="    o
        o
ooo"><em>magic smoke</em></span>.</p>
<p>The Elves don&#39;t need any help loading the <a href="https://en.wikipedia.org/wiki/Magic_smoke" target="_blank">magic smoke</a> onto the train, so you spend a few minutes exploring the interesting machines in the facility. In one room, a group of Elves is struggling to operate what appears to be a normal <a href="https://en.wikipedia.org/wiki/Microwave_oven" target="_blank">microwave</a>.</p>
<p>As you approach, you discover that the Elves are just trying to figure out how to input the appropriate cook time for their lunch. Once you&#39;re close enough to read the button labels, you immediately realize the problem: this isn&#39;t actually a normal microwave at all. It&#39;s a <em>fancy microwave</em>.</p>
<p>Fancy microwaves are similar to normal microwaves. They have a screen which can display digits, and they have buttons that let you input the cook time. However, one important difference is that fancy microwaves have <em>unusual buttons</em> (for optimized product experience ergonomics, apparently).</p>
<p>The screen initially displays the value <code>0</code>. The available buttons (your puzzle input) might be any of the following, where <code>A</code> and <code>B</code> are placeholders for numbers:</p>
<ul>
<li><code><em>[A]</em></code>: When pressed, appends <code>A</code> to the displayed value. (If the displayed value was <code>0</code>, it is replaced with <code>A</code> instead.) So, if the screen currently shows <code>0</code>, pushing <code>[3]</code> once would change the value to <code>3</code>, and pushing it a second time would change the value to <code>33</code>.</li>
<li><code><em>[*A]</em></code>: When pressed, multiplies the displayed value by <code>A</code>. If the screen currently shows <code>0</code>, pushing <code>[*11]</code> once would leave the value as <code>0</code>; if the screen currently shows <code>123</code>, pushing <code>[*11]</code> would change the value to <code>1353</code>.</li>
<li><code><em>[/A]</em></code>: When pressed, divides the displayed value by <code>A</code>, rounded down. If the screen currently shows <code>118</code>, pushing <code>[/7]</code> would change the value to <code>16</code>; pushing <code>[/7]</code> again would change the value to <code>2</code>.</li>
<li><code><em>[A-&gt;B]</em></code>: When pressed, replaces all instances of <code>A</code> in the displayed value with <code>B</code>. If the screen currently shows <code>101</code>, pushing <code>[1-&gt;8]</code> would change the value to <code>808</code>. If the screen currently shows <code>0</code>, pushing <code>[0-&gt;8]</code> would change the value to <code>8</code>.</li>
<li><code><em>[oct]</em></code>: When pressed, replaces the displayed value with the digits of its <a href="https://en.wikipedia.org/wiki/Octal" target="_blank">octal</a> representation. If the screen currently shows <code>123</code>, pushing <code>[oct]</code> would change the value to <code>173</code>; pushing <code>[oct]</code> a second time would change the value to <code>255</code>.</li>
<li><code><em>[bksp]</em></code>: When pressed, removes the rightmost digit of the displayed value. (If the displayed value only had one digit, the value becomes <code>0</code> instead.) If the screen currently shows <code>26</code>, pushing <code>[bksp]</code> would change the value to <code>2</code>; pushing <code>[bksp]</code> a second time would change the value to <code>0</code>, and pushing <code>[bksp]</code> again would leave the value as <code>0</code>.</li>
</ul>
<p>Rather than call you every time they want to cook something in the microwave, the Elves would like to know <em>every number that they can reach with at most three button presses</em> (starting from the screen displaying <code>0</code>).</p>
<p>For example, suppose the fancy microwave had these buttons:</p>
<pre><code>[9] [*9] [/2] [1-&gt;9] [oct] [bksp]
</code></pre>
<p>Starting from <code>0</code>, you could obtain the following numbers with <em>at most three button presses</em> (where each number is followed by an example method to obtain it):</p>
<pre><code>0: (no buttons pushed)
1: [9][oct][bksp]
2: [9][/2][/2]
4: [9][/2]
5: [9][oct][/2]
8: [9][*9][bksp]
9: [9]
11: [9][oct]
13: [9][oct][oct]
36: [9][/2][*9]
40: [9][*9][/2]
49: [9][9][/2]
81: [9][*9]
89: [9][*9][1-&gt;9]
99: [9][9]
119: [9][oct][9]
121: [9][*9][oct]
143: [9][9][oct]
729: [9][*9][*9]
819: [9][*9][9]
891: [9][9][*9]
999: [9][9][9]
</code></pre>
<p>The sum of all of these numbers (counting each distinct number only once) is <code><em>4268</em></code>.</p>
<p>Considering just the buttons on the Elves&#39; fancy microwave, <em>what is the sum of every number reachable in at most three button presses?</em></p>
<h2 id="part2">--- Part Two ---</h2><p>Sometimes, when their code is <a href="https://xkcd.com/303/" target="_blank">compiling</a>, the Elves have time for <em>more</em> than three button presses. They&#39;d like to know <em>every</em> number they can make using the buttons on the fancy microwave.</p>
<p>Of course, even fancy microwaves have limits, regardless of what the fancy salespeople want you to believe. In this case, the fancy microwave&#39;s screen can only display <em>at most four digits</em>. As a safety feature, if a button would cause the value displayed by the screen to exceed four digits, that button instead <em>does nothing</em>.</p>
<p>So, if the displayed value were <code>4096</code>, pushing <code>[*2]</code> would change the value to <code>8192</code>. However, pushing <code>[*2]</code> while the screen shows <code>8192</code> would have no effect, leaving the displayed value as <code>8192</code>.</p>
<p>Consider the above example again. Starting from <code>0</code>, you could obtain many different numbers with <em>any number of button presses</em>. The sum of every distinct number you could obtain is <code><em>35332647</em></code>.</p>
<p><em>What is the sum of every number reachable in any number of button presses?</em></p>

```
=========
Problem #1
Result: 23141
Time: 13.696µs
=========
Problem #2
Result: 40354128
Time: 1.073929ms
=========
```