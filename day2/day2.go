package day2

import (
	"fmt"
	"strings"
)

var Program = "bvboobvrobrovvvyvrorovrobrooyvvyboorbybbyrrorvoorobboryorbyrvvvbovvboovvrobrovooyrvbvboorrvvyybvvrobyroyrrvvvorobororrrobvyovobyryrroovvorobooyororoyoooryrbvobroyyoovorrbroryryoyvbvoryvvovvoovoryooorbvorryoovvvovoooyoyrvoyybvoboooorrrbrborrrrroyoooryvorryyvrvrovvvorovorvorrrrroyroyobvvvobryyovyyrrbyrbyorrrooyryyoovobbrrooovorovvbbbrrboovybvyoyrrorobobvrbvoorroyoorrvrrrvrvrooroorvvrobvvoobvvoovyvyyorrobvrovyroovovovrorvvorbvovbrovvrorovoryvvoorvovrrovbvbbyvbrborrrborbvrbrorvovrrbrvrvrvoorbbvrobvobvoroorrooorbrovoobooybobvvbyyrvovvrvrvoovoroobrrrryovrooyrvvrryrvrrrovovoborvyvbooooooryroybryrovvyobrboboorvryyvbobvrrrooroovbybbvorobboooryobvorovroorrvroyobvvoovobooooroyoyovrboobovrvybyrroryoryyyooovvyoovrrroyovvobvobvrvbvbbvbvvroyboororooyrvvorrvyybyrorovyrvooorrovbovybboovrboovvvrvborrorvvrorobvrboybovvoobvvoovyryryyyorvrvovvbrvovbvybbvvvbrvvovvvorbbrorrryvrbooyybyoovrvbyvboovorvbborvoobvoovrrvrvrrbrvbbovryrbvvooovroorovroyborbrrorvyvrrbbrbvvrrvyobryovrbyvrrrooo"
var waypoints = "roygbv"

func Rearrang(program string) string {
	rearrangewaypoints := "rvbgyo"

	output := ""
	for _, b := range []byte(rearrangewaypoints) {

		for i := 0; i < strings.Count(program, string(b)); i++ {
			output += string(b)
		}
	}
	fmt.Println(output)
	return output
}
func Day2(program string) int {

	totalTravel := 0
	previousWaypoint := 1
	for _, command := range []byte(program) {
		travel := 0
		waypoint := strings.Index(waypoints, string(command))
		waypoint++
		if previousWaypoint < waypoint {
			travel += waypoint - previousWaypoint
		} else {
			travel += len(waypoints) - previousWaypoint + waypoint
		}
		// fmt.Println(string(command), travel)

		totalTravel += travel
		previousWaypoint = waypoint
	}
	return totalTravel
}
