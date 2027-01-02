package main

// potionHeal is what item.health_potion gives back.
const potionHeal = 30

// use answers USE <item>. Only the health potion can be used: it heals and
// is consumed. USE is not in the RFC, so the reply and the error follow the
// TAKE and DROP style (the error code is a placeholder).
func (c *client) use(query string) {
	id, ok := find(c.inventory, query)
	if !ok {
		c.send("ERR 404 ITEM_NOT_IN_INVENTORY")
		return
	}
	if id != "item.health_potion" {
		c.send("ERR 408 ITEM_NOT_USABLE")
		return
	}
	c.inventory = without(c.inventory, id)
	c.hp.Store(min(c.hp.Load()+potionHeal, 100))
	c.send("OK used=" + id)
}
