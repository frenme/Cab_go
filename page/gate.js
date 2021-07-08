(function () {
  var e = React.createElement;
  var Cab = window.Cab;

  Cab.Home = function (props) {
    var open = 0;
    var drivers = 0;
    (props.board || []).forEach(function (row) {
      open += row.open || 0;
      drivers += row.drivers || 0;
    });
    return e("div", null,
      e("section", { className: "hero" },
        e("div", null,
          e("p", { className: "kicker" }, "City desk"),
          e("h1", null, "Where to?"),
          e("p", { className: "lede" }, "Ask for a car in this city. The fare is fixed before a driver takes the trip.")
        ),
        e("div", { className: "roles" },
          e("button", { type: "button", className: "role", onClick: function () { props.onPick("rider"); } },
            e("strong", null, "I need a taxi"),
            e("span", null, "Choose a pickup, a dropoff, and send the request.")
          ),
          e("button", { type: "button", className: "role", onClick: function () { props.onPick("driver"); } },
            e("strong", null, "I drive"),
            e("span", null, "Go online and take a trip that starts in your area.")
          )
        )
      ),
      e("p", { className: "board-label" }, open + (open === 1 ? " open trip" : " open trips") + " · " + drivers + (drivers === 1 ? " driver" : " drivers") + " online"),
      props.board && props.board.length ? e("div", { className: "board" }, props.board.map(function (row) {
        return e("article", { className: "tile", key: row.area },
          e("span", null, row.area),
          e("b", null, String(row.open)),
          e("small", null, row.drivers + " online"),
          e("p", null, row.note)
        );
      })) : e("p", { className: "lede" }, "Loading the city."),
      e("p", { className: "hint" }, "A driver only sees a trip that starts in their area.")
    );
  };
})();
