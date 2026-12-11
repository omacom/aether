local active_border_color = { colors = { "rgba(9e2418dd)", "rgba(cc432edd)", "rgba(cc432edd)", "rgba(d27a3abb)" }, angle = 45 }
local inactive_border_color = "rgba(3d1f1c99)"

hl.config({
  general = {
    gaps_in = 5,
    gaps_out = 12,
    border_size = 2,

    col = {
      active_border = active_border_color,
      inactive_border = inactive_border_color,
    },
  },

  group = {
    col = {
      border_active = active_border_color,
      border_inactive = inactive_border_color,
    },

    groupbar = {
      text_color = "rgb(d8b8a2)",
      text_color_inactive = "rgba(c2a08e90)",
      col = {
        active = "rgba(cc432e40)",
        inactive = "rgba(150b0b80)",
      },
    },
  },

  decoration = {
    rounding = 12,

    -- The focused window gets a faint ember red glow; the rest only cast a dark
    -- shadow. Kept faint (28) so it reads as a soft halo.
    shadow = {
      enabled = true,
      range = 22,
      render_power = 3,
      color = "rgba(cc432e28)",
      color_inactive = "rgba(09050599)",
    },

    blur = {
      enabled = true,
      size = 8,
      passes = 3,
    },
  },

  animations = {
    enabled = true,
  },
})
