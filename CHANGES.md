# Change history of the dot package

## v1.11.3 - 2026-12-27

- Write nested subgraphs in Mermaid diagrams (#53), Jet <87205129+Jetttyy777@users.noreply.github.com>

## v1.11.2 - 2026-12-23

- Use undirected edges in subgraphs of undirected graphs (#52), Jet <87205129+Jetttyy777@users.noreply.github.com>

## v1.11.1 - 2026-12-21

- Keep edges and ranks to subgraph nodes in DeepCopy (#50), Leonardo Arias Fonseca <leo@flashbots.net>
- Stop WalkEdges across sibling subgraphs (#45), Immortal White <waldpeter123321@gmail.com>
- Do not hide the built-in copy in DeepCopy (#51), Leonardo Arias Fonseca <leo@flashbots.net>
- Number Mermaid edges across subgraphs (#47), Leonardo Arias Fonseca <leo@flashbots.net>
- Accept non-string style, linkStyle and animate values in Mermaid (#49), Leonardo Arias Fonseca <leo@flashbots.net>
- Map the Mermaid shape "rhombus" from a string (#48), Leonardo Arias Fonseca <leo@flashbots.net>
- Fix two typos in the README's Mermaid attributes table (#46), Leonardo Arias Fonseca <leo@flashbots.net>

## v1.11.0 - 2026-02-07

- add Graph.HasNodeWithID(id string) bool

## v1.10.0 - 2025-12-03

- add Node.Apply
- add Edge.Apply
- handle Mermaid linkStyle for Edge
- handle Mermaid animate for Edge
- spaces around Mermaid edges

## v1.9.2 - 2025-10-07

- add Node.HasDefaultLabel()

## v1.9.1 - 2025-09-14

- do not use exe permission on exported dot files (thx come-maiz)

## v1.9.0 - 2025-07-25

- add Graph.WalkEdges(func(edge Edge) bool)

## v1.8.0

- add Graph.DeepCopy(func(edge Edge) bool) (thx @jasonmadigan)

## v1.7.0

- add GetAttributes (Node and Edge) (thx @jasonmadigan)

## v1.6.4

- fix mermaid generation with string shape in node (issue #40)

## v1.6.3

- fix empty label for mermaid
- allow link attribute for edge in mermaid

## v1.6.2

- fix issue #38 : incorrect handling of strict option (thx kiambogo)

## v1.6.1 - 2024-01-17

- deprecated MermaidShapeCirle => use MermaidShapeCircle

## v1.6.0 - 2023-07-30

- add Record builder

## v1.5.0 - 2023-06-20

- add GetID on Graph

## v1.4.0 - 2023-03-28

- add Composite extension

## v1.3.0 - 2023-02-21

- Escape/quote mermaid
- add FindNodeWithLabel 

## v1.2.0 - 2022-11-18

- add BidirectionalEdge #28

## v1.1.0 - 2022-11-07

- add support for Mermaid graph out.

## v1.0.0 - 2022-06-22

- add support for port, see https://github.com/emicklei/dot/pull/25 (thx v-electrolux)

## v0.16.0 - 2021-05-04

- add DeleteNote, see https://github.com/emicklei/dot/pull/24

## v0.15.0 - 2020-10-30

- add Node initializer, see Issue #15
- add Edge initializer

## v0.14.0 - 2020-08-25

- add Attrs for conveniently adding multiple label=value attribute pairs.

## v0.13.0 - 2020-08-22

- add FindSubgraph

## v0.12.0 - 2020-08-20

- Added style methods to Edge to easily add bold,dotted and dashed lines. (#21)

## v0.11.0 - 2020-05-16

- add functionality to find node by id
- add function to find all nodes of a graph

## v0.10.2 - 2020-01-31 

- Fix indexing subgraphs by label ; must use id. Issue #16
- Add Label(newLabel) to Graph
- Add Delete(key) to AttributesMap
- Use internal ids for subgraphs

## v0.10.0

- Allow setting same rank for a group of nodes
- Introduce Literal attribute type
- Introduce Node.Label(string) function

## v0.9.2 and earlier

- Add support for HTML attributes.
- fixed undirected transitions
- Change how node is printed, so that attributes only affect individual node
