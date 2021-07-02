(function () {
  var e = React.createElement;
  var Cab = window.Cab;

  Cab.Banner = function (props) {
    if (!props.text) {
      return null;
    }
    return e("p", { className: "err", role: "alert" }, props.text);
  };

  Cab.Field = function (props) {
    return e("label", { className: "field" },
      e("span", null, props.label),
      props.children
    );
  };

  function line(trip) {
    var parts = ["Rider " + trip.riderName];
    if (trip.driverName) {
      parts.push(trip.driverName);
    }
    if (trip.car) {
      parts.push(trip.car);
    }
    if (trip.plate) {
      parts.push(trip.plate);
    }
    return parts.join(" · ");
  }

  Cab.Slip = function (props) {
    var trip = props.trip;
    var steps = trip.steps && trip.steps.length ? trip.steps : [trip.status];
    return e("article", { className: "slip" },
      e("div", { className: "slip-top" },
        e("strong", { className: "route" }, trip.from + " → " + trip.to),
        e("span", { className: "status " + trip.status }, Cab.words[trip.status] || trip.status)
      ),
      e("p", { className: "fare-inline" }, Cab.money(trip.fare)),
      e("p", { className: "meta" }, line(trip)),
      trip.note ? e("p", { className: "note" }, trip.note) : null,
      e("ol", { className: "steps" }, steps.map(function (step, index) {
        return e("li", {
          key: step + "-" + index,
          className: step === trip.status ? "now" : ""
        }, Cab.words[step] || step);
      })),
      props.action || null
    );
  };
})();
