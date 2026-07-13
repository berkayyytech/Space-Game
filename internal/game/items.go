package game

import "fmt"

type ItemCategory string

const (
	CategoryMineral ItemCategory = "Mineral"
	CategoryTech    ItemCategory = "Tech"
	CategoryScrap   ItemCategory = "Scrap"
	CategoryMedical ItemCategory = "Medical"
)

type Item struct {
	ID          string
	Name        string
	Description string
	Category    ItemCategory
	Value       int
}

type InventorySlot struct {
	Item     Item
	Quantity int
}

type Inventory struct {
	Slots       []InventorySlot
	Capacity    int
	CurrentLoad int
}

func NewInventory(capacity int) Inventory {
	return Inventory{
		Slots:       make([]InventorySlot, 0),
		Capacity:    capacity,
		CurrentLoad: 0,
	}
}

// AddItem returns leftover quantity if capacity is reached
func (inv *Inventory) AddItem(item Item, quantity int) (added, remainder int) {
	spaceLeft := inv.Capacity - inv.CurrentLoad
	if spaceLeft <= 0 {
		return 0, quantity
	}

	canAdd := quantity
	if canAdd > spaceLeft {
		canAdd = spaceLeft
	}

	// Check if item already exists in a slot
	for i := range inv.Slots {
		if inv.Slots[i].Item.ID == item.ID {
			inv.Slots[i].Quantity += canAdd
			inv.CurrentLoad += canAdd
			return canAdd, quantity - canAdd
		}
	}

	// Otherwise, add a new slot
	inv.Slots = append(inv.Slots, InventorySlot{Item: item, Quantity: canAdd})
	inv.CurrentLoad += canAdd
	return canAdd, quantity - canAdd
}

func (inv *Inventory) RemoveItem(itemID string, quantity int) error {
	for i := range inv.Slots {
		if inv.Slots[i].Item.ID == itemID {
			if inv.Slots[i].Quantity < quantity {
				return fmt.Errorf("not enough items")
			}
			inv.Slots[i].Quantity -= quantity
			inv.CurrentLoad -= quantity
			
			// Remove slot if empty
			if inv.Slots[i].Quantity == 0 {
				inv.Slots = append(inv.Slots[:i], inv.Slots[i+1:]...)
			}
			return nil
		}
	}
	return fmt.Errorf("item not found")
}

// Common items
var (
	ItemScrapMetal = Item{ID: "scrap_metal", Name: "Scrap Metal", Category: CategoryScrap, Value: 10}
	ItemUranium    = Item{ID: "raw_uranium", Name: "Raw Uranium", Category: CategoryMineral, Value: 50}
	ItemAICore     = Item{ID: "ai_core", Name: "Ancient AI Core", Category: CategoryTech, Value: 500}
	ItemMedkit     = Item{ID: "medkit", Name: "Medical Kit", Category: CategoryMedical, Value: 100}
)
