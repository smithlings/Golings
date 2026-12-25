03_loops/04_labels

break leaves the innermost for, switch or select. A case ends by itself, so a
break at the end of one does nothing. When you see one there, somebody
probably meant the loop. continue is different: it always belongs to the loop,
even inside a switch.
