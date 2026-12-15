package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The cross-check fixtures mix many constructs in one realistic unit. Each
// expectation was counted by hand, item by item.

// breakdown is the unit's item counts, without the items it never met.
func (u acceptanceUnit) breakdown() map[string]int {
	out := map[string]int{}
	for _, i := range u.Items {
		if i.Count > 0 {
			out[i.ID] = i.Count
		}
	}
	return out
}

func TestAcceptanceCrossCheckTypeScript(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceTS, limit: 50}, map[string]string{
		"src/money.ts": "export class Money { constructor(readonly cents: number) {} }\n",
		"src/cart.ts": `import { Money } from "./money";
import { EventEmitter } from "events";

export class Cart extends EventEmitter {
  private items: Money[] = [];
  add(m: Money, qty?: number): void {
    if (qty === undefined || qty <= 0) {
      return;
    }
    for (let i = 0; i < qty; i++) {
      this.items.push(m);
    }
  }
  total(): number {
    try {
      return this.items.reduce((sum, m) => sum + m.cents, 0);
    } catch {
      return 0;
    }
  }
  label(): string {
    return this.items.length > 0 ? "full" : "empty";
  }
}

export function describe(c: Cart, discount?: number): string {
  switch (c.total() > 100 ? "big" : "small") {
    case "big":
      return ` + "`big ${discount ?? 0}`" + `;
    default:
      return "small";
  }
}
`,
	})
	cart := run.unit(t, "Cart")
	assert.Equal(t, map[string]int{
		"contextual_coupling": 1, "conditional_branch": 1, "logical_operator": 1, "loop": 1,
		"exception_handling": 2, "function_argument": 1, "conditional_expression": 1,
	}, cart.breakdown(), "EventEmitter is a Node built-in: no inheritance")
	assert.Equal(t, 8, cart.Total)
	describe := run.unit(t, outsideTypes("src/cart.ts"))
	assert.Equal(t, map[string]int{
		"contextual_coupling": 1, "conditional_expression": 1, "switch_case": 2, "optional_chaining": 1,
	}, describe.breakdown(), "Cart is another unit of the same file in type mode")
	assert.Equal(t, 5, describe.Total)
	assert.Empty(t, run.report.Uncovered)
}

func TestAcceptanceCrossCheckJava(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceJava, limit: 50}, map[string]string{
		javaDir + "Base.java":  "package com.acme.app;\n\npublic abstract class Base {}\n",
		javaDir + "Money.java": "package com.acme.app;\n\npublic record Money(int cents) {}\n",
		javaDir + "Plan.java":  "package com.acme.app;\n\npublic enum Plan { GOLD, SILVER, BRONZE }\n",
		javaDir + "Checkout.java": `package com.acme.app;

import java.util.List;

public class Checkout extends Base implements Runnable {
  private final List<Money> lines;

  Checkout(List<Money> lines) {
    this.lines = lines;
  }

  public void run() {
    for (Money m : lines) {
      if (m.cents() > 0 && m.cents() < 100) {
        System.out.println(m);
      } else if (m.cents() == 0) {
        continue;
      } else {
        break;
      }
    }
  }

  int kind(Plan p) {
    switch (p) {
      case GOLD:
        return 2;
      case SILVER:
        return 1;
      default:
        return p == Plan.BRONZE ? 0 : -1;
    }
  }

  long count() {
    try {
      return lines.stream().filter(m -> m.cents() > 0).count();
    } catch (IllegalStateException e) {
      return 0;
    }
  }
}
`,
	})
	checkout := run.unit(t, "Checkout")
	assert.Equal(t, map[string]int{
		"inheritance": 1, "contextual_coupling": 3, "loop": 1, "conditional_branch": 3,
		"logical_operator": 1, "switch_case": 3, "conditional_expression": 1,
		"exception_handling": 2, "function_argument": 1,
	}, checkout.breakdown(), "Base, Money and Plan; List and Runnable are JDK types")
	assert.Equal(t, 16, checkout.Total)
}

func TestAcceptanceCrossCheckGo(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceGo, limit: 50}, map[string]string{
		"shop/types.go": "package shop\n\ntype Line struct{ Qty, Price int }\n\ntype Owner struct{ Name string }\n",
		"shop/cart.go": `package shop

import (
	"errors"
	"fmt"
)

type Cart struct {
	Lines []Line
	Owner
}

func (c *Cart) Total() (int, error) {
	if len(c.Lines) == 0 {
		return 0, errors.New("empty")
	}
	sum := 0
	for _, l := range c.Lines {
		switch {
		case l.Qty > 0 && l.Price > 0:
			sum += l.Qty * l.Price
		default:
			fmt.Println("skip")
		}
	}
	return sum, nil
}

func Load(f func() (*Cart, error)) (*Cart, error) {
	c, err := f()
	if err != nil {
		return nil, err
	}
	return c, nil
}
`,
	})
	cart := run.unit(t, "Cart")
	assert.Equal(t, map[string]int{
		"contextual_coupling": 2, "conditional_branch": 1, "loop": 1, "switch_case": 2, "logical_operator": 1,
	}, cart.breakdown(), "Line as a field type and Owner as an embedded type")
	assert.Equal(t, 7, cart.Total)
	load := run.unit(t, outsideTypes("shop/cart.go"))
	assert.Equal(t, map[string]int{"contextual_coupling": 1, "error_check": 1}, load.breakdown())
	assert.Equal(t, 2, load.Total)
}

func TestAcceptanceCrossCheckKotlin(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceKotlin, limit: 50}, map[string]string{
		kotlinDir + "Item.kt": "package com.acme.app\n\ndata class Item(val name: String, val qty: Int, val price: Int)\n\nopen class Base\n",
		kotlinDir + "Basket.kt": `package com.acme.app

class Basket(private val items: List<Item>) : Base() {
    fun total(): Int {
        var sum = 0
        for (i in items) {
            if (i.qty > 0 && i.price > 0) {
                sum += i.qty * i.price
            }
        }
        return sum
    }

    fun label(): String = when {
        items.isEmpty() -> "empty"
        else -> "full"
    }

    fun first(): String = items.firstOrNull()?.name ?: "none"

    fun names(): List<String> = items.map { it.name }
}
`,
	})
	basket := run.unit(t, "Basket")
	assert.Equal(t, map[string]int{
		"inheritance": 1, "contextual_coupling": 2, "loop": 1, "conditional_branch": 1,
		"logical_operator": 1, "switch_case": 2, "optional_chaining": 2, "function_argument": 1,
	}, basket.breakdown(), "Base and Item; List is a Kotlin standard type")
	assert.Equal(t, 11, basket.Total)
}
