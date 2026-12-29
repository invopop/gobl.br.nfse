package addon_test

import (
	"testing"

	"github.com/invopop/gobl.br.nfse/addon"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
)

func TestItemValidation(t *testing.T) {
	tests := []struct {
		name string
		item *org.Item
		err  string
	}{
		{
			name: "valid item",
			item: &org.Item{
				Name: "Test Service",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					addon.ExtKeyService: "12345678",
				}),
			},
		},
		{
			name: "valid item with all IBS/CBS extensions",
			item: &org.Item{
				Name: "Test Service",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					addon.ExtKeyService:   "12345678",
					addon.ExtKeyOperation: "030101",
					addon.ExtKeyTaxStatus: "000",
					addon.ExtKeyTaxClass:  "000001",
				}),
			},
		},
		{
			name: "valid Simples Nacional activity",
			item: &org.Item{
				Name: "Test Service",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					addon.ExtKeyService:         "12345678",
					addon.ExtKeySimplesActivity: "07",
				}),
			},
		},
		{
			name: "nil item",
			item: nil,
		},
		{
			name: "missing extensions",
			item: &org.Item{
				Name: "Test",
			},
			err: "item requires 'br-nfse-service' extension",
		},
		{
			name: "empty extensions",
			item: &org.Item{
				Name: "Test",
				Ext:  tax.ExtensionsOf(cbc.CodeMap{}),
			},
			err: "item requires 'br-nfse-service' extension",
		},
		{
			name: "missing extension",
			item: &org.Item{
				Name: "Test",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					"random": "12345678",
				}),
			},
			err: "item requires 'br-nfse-service' extension",
		},
		{
			name: "only operation extension",
			item: &org.Item{
				Name: "Test",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					addon.ExtKeyService:   "12345678",
					addon.ExtKeyOperation: "030101",
				}),
			},
			err: "item extensions 'br-nfse-operation', 'br-nfse-tax-status', and 'br-nfse-tax-class' must all be present or all absent",
		},
		{
			name: "only tax status extension",
			item: &org.Item{
				Name: "Test",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					addon.ExtKeyService:   "12345678",
					addon.ExtKeyTaxStatus: "000",
				}),
			},
			err: "item extensions 'br-nfse-operation', 'br-nfse-tax-status', and 'br-nfse-tax-class' must all be present or all absent",
		},
		{
			name: "only tax class extension",
			item: &org.Item{
				Name: "Test",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					addon.ExtKeyService:  "12345678",
					addon.ExtKeyTaxClass: "000001",
				}),
			},
			err: "item extensions 'br-nfse-operation', 'br-nfse-tax-status', and 'br-nfse-tax-class' must all be present or all absent",
		},
		{
			name: "invalid Simples Nacional activity",
			item: &org.Item{
				Name: "Test Service",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					addon.ExtKeyService:         "12345678",
					addon.ExtKeySimplesActivity: "15",
				}),
			},
			err: "item extension 'br-nfse-simples-activity' must be a valid code",
		},
	}

	for _, ts := range tests {
		t.Run(ts.name, func(t *testing.T) {
			err := rules.Validate(ts.item, withAddonContext())
			if ts.err == "" {
				assert.NoError(t, err)
			} else {
				if assert.Error(t, err) {
					assert.Contains(t, err.Error(), ts.err)
				}
			}
		})
	}
}
