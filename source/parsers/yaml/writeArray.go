package yaml

import "fmt"
import "sort"
import "strings"

func writeArray(builder *strings.Builder, node *Node, indent int) {

	indentation := strings.Repeat(" ", indent)

	for _, child := range node.ArrayChildren {

		switch child.Kind {

		case ScalarNode:

			builder.WriteString(
				fmt.Sprintf(
					"%s- %s\n",
					indentation,
					child.Value,
				),
			)

		case ObjectNode:

			keys := make([]string, 0, len(child.ObjectChildren))

			for key := range child.ObjectChildren {
				keys = append(keys, key)
			}

			sort.Strings(keys)

			for index, key := range keys {

				prefix := indentation + "- "

				if index > 0 {
					prefix = indentation + "  "
				}

				value := child.ObjectChildren[key]

				switch value.Kind {

				case ScalarNode:

					builder.WriteString(
						fmt.Sprintf(
							"%s%s: %s\n",
							prefix,
							key,
							value.Value,
						),
					)

				case ObjectNode, ArrayNode:

					builder.WriteString(
						fmt.Sprintf(
							"%s%s:\n",
							prefix,
							key,
						),
					)

					writeNode(builder, value, indent+4)

				}

			}

		case ArrayNode:

			builder.WriteString(
				fmt.Sprintf(
					"%s-\n",
					indentation,
				),
			)

			writeNode(builder, child, indent+2)

		}

	}

}
