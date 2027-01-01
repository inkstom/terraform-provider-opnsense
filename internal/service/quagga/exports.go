package quagga

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewSingletonResource(bgpDefinition),
		generic.NewResource(bgpASPathDefinition),
		generic.NewResource(bgpCommunityListDefinition),
		generic.NewResource(bgpNeighborDefinition),
		generic.NewResource(bgpPrefixListDefinition),
		generic.NewResource(bgpRouteMapDefinition),
		generic.NewResource(bgpRedistributionDefinition),
		generic.NewSingletonResource(bfdDefinition),
		generic.NewResource(bfdNeighborDefinition),
		generic.NewResource(bgpPeerGroupDefinition),
		generic.NewSingletonResource(generalDefinition),
		generic.NewSingletonResource(ripDefinition),
		generic.NewSingletonResource(staticDefinition),
		generic.NewResource(staticRouteDefinition),
		generic.NewSingletonResource(ospfDefinition),
		generic.NewResource(ospfAreaDefinition),
		generic.NewResource(ospfInterfaceDefinition),
		generic.NewResource(ospfNeighborDefinition),
		generic.NewResource(ospfNetworkDefinition),
		generic.NewResource(ospfPrefixListDefinition),
		generic.NewResource(ospfRedistributionDefinition),
		generic.NewResource(ospfRouteMapDefinition),
		generic.NewSingletonResource(ospf6Definition),
		generic.NewResource(ospf6AreaDefinition),
		generic.NewResource(ospf6InterfaceDefinition),
		generic.NewResource(ospf6PrefixListDefinition),
		generic.NewResource(ospf6RedistributionDefinition),
		generic.NewResource(ospf6RouteMapDefinition),
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(bgpDefinition),
		generic.NewDataSource(bgpASPathDefinition),
		generic.NewDataSource(bgpCommunityListDefinition),
		generic.NewDataSource(bgpNeighborDefinition),
		generic.NewDataSource(bgpPrefixListDefinition),
		generic.NewDataSource(bgpRouteMapDefinition),
		generic.NewDataSource(bgpRedistributionDefinition),
		generic.NewDataSource(bfdDefinition),
		generic.NewDataSource(bfdNeighborDefinition),
		generic.NewDataSource(bgpPeerGroupDefinition),
		generic.NewDataSource(generalDefinition),
		generic.NewDataSource(ripDefinition),
		generic.NewDataSource(staticDefinition),
		generic.NewDataSource(staticRouteDefinition),
		generic.NewDataSource(ospfDefinition),
		generic.NewDataSource(ospfAreaDefinition),
		generic.NewDataSource(ospfInterfaceDefinition),
		generic.NewDataSource(ospfNeighborDefinition),
		generic.NewDataSource(ospfNetworkDefinition),
		generic.NewDataSource(ospfPrefixListDefinition),
		generic.NewDataSource(ospfRedistributionDefinition),
		generic.NewDataSource(ospfRouteMapDefinition),
		generic.NewDataSource(ospf6Definition),
		generic.NewDataSource(ospf6AreaDefinition),
		generic.NewDataSource(ospf6InterfaceDefinition),
		generic.NewDataSource(ospf6PrefixListDefinition),
		generic.NewDataSource(ospf6RedistributionDefinition),
		generic.NewDataSource(ospf6RouteMapDefinition),
	}
}
