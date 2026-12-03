// Code generated from the Image-Charts API specification. DO NOT EDIT.

package imagecharts

// Cht returns a copy of the chart with the "cht" parameter set.
//
// Chart type.
//
// bvg= grouped bar chart, bvs= stacked bar chart, lc=line chart, ls=sparklines, p=pie chart. gv=graph viz Three-dimensional pie chart (p3) will be rendered in 2D, concentric pie chart are not supported. [Optional, line charts only] You can add :nda after the chart type in line charts to hide the default axes.
//
// Reference: https://documentation.image-charts.com/reference/chart-type/
func (c ImageCharts) Cht(value string) ImageCharts {
	return c.with("cht", value)
}

// Chd returns a copy of the chart with the "chd" parameter set.
//
// chart data. At most 1,000 series, chm line markers included, and 10,080 points in total.
//
// Reference: https://documentation.image-charts.com/reference/data-format/
func (c ImageCharts) Chd(value string) ImageCharts {
	return c.with("chd", value)
}

// Chds returns a copy of the chart with the "chds" parameter set.
//
// data format with custom scaling.
//
// You can configure some charts to scale automatically to fit their data with chds=a. The chart will be scaled so that the largest value is at the top of the chart and the smallest (or zero, if all values are greater than zero) will be at the bottom. Otherwise the "<series_1_min>,<series_1_max>,...,<series_n_min>,<series_n_max>" format set one or more minimum and maximum permitted values for each data series, separated by commas. You must supply both a max and a min. If you supply fewer pairs than there are data series, the last pair is applied to all remaining data series. Note that this does not change the axis range; to change the axis range, you must set the chxr parameter. Valid values range from (+/-)9.999e(+/-)199. You can specify values in either standard or E notation.
//
// Reference: https://documentation.image-charts.com/reference/data-format/#text-format-with-custom-scaling
func (c ImageCharts) Chds(value string) ImageCharts {
	return c.with("chds", value)
}

// Choe returns a copy of the chart with the "choe" parameter set.
//
// QRCode data encoding.
//
// How to encode the data in the QR code. 'UTF-8' is the default and only supported value. Contact our team if you wish to have support for Shift_JIS and/or ISO-8859-1.
//
// Reference: https://documentation.image-charts.com/qr-codes/#data-encoding
func (c ImageCharts) Choe(value string) ImageCharts {
	return c.with("choe", value)
}

// Chld returns a copy of the chart with the "chld" parameter set.
//
// QRCode error correction level and optional margin.
//
// Default value: L|4
//
// Reference: https://documentation.image-charts.com/qr-codes/#error-correction-level-and-margin
func (c ImageCharts) Chld(value string) ImageCharts {
	return c.with("chld", value)
}

// Chxr returns a copy of the chart with the "chxr" parameter set.
//
// Axis data-range.
//
// You can specify the range of values that appear on each axis independently, using the chxr parameter. Note that this does not change the scale of the chart elements (use chds for that), only the scale of the axis labels.
//
// Reference: https://documentation.image-charts.com/reference/chart-axis/#axis-range
func (c ImageCharts) Chxr(value string) ImageCharts {
	return c.with("chxr", value)
}

// Chof returns a copy of the chart with the "chof" parameter set.
//
// Image output format.
//
// Some clients like Flowdock/Facebook messenger and so on, needs an URL to ends with a valid image extension file to display the image, use this parameter at the end your URL to support them. Valid values are ".png", ".svg" and ".gif". Only QRCodes and GraphViz support svg output.
//
// Default value: .png
//
// Reference: https://documentation.image-charts.com/reference/output-format/
func (c ImageCharts) Chof(value string) ImageCharts {
	return c.with("chof", value)
}

// Chs returns a copy of the chart with the "chs" parameter set.
//
// Chart size (<width>x<height>).
//
// Maximum chart size for all charts except maps is 998,001 pixels total (Google Image Charts was limited to 300,000), and maximum width or length is 999 pixels.
//
// Reference: https://documentation.image-charts.com/reference/chart-size/
func (c ImageCharts) Chs(value string) ImageCharts {
	return c.with("chs", value)
}

// Chdl returns a copy of the chart with the "chdl" parameter set.
//
// Text for each series, to display in the legend. Each text between pipes holds at most 10,000 characters. The texts of chtt, chdl, chl and chxl hold at most 10,000 characters together that are not printable ASCII: accented letters, other scripts, emoji and line breaks.
//
// Format: <data_series_1_label>|...|<data_series_n_label>. The text for the legend entries. Each label applies to the corresponding series in the chd array. Use a + mark for a space. If you do not specify this parameter, the chart will not get a legend. There is no way to specify a line break in a label. The legend will typically expand to hold your legend text, and the chart area will shrink to accommodate the legend.
//
// Reference: https://documentation.image-charts.com/reference/legend-text-and-style/
func (c ImageCharts) Chdl(value string) ImageCharts {
	return c.with("chdl", value)
}

// Chdls returns a copy of the chart with the "chdls" parameter set.
//
// Chart legend text and style.
//
// Specifies the color and font size of the legend text. <color>,<size>.
//
// Default value: 000000
//
// Reference: https://documentation.image-charts.com/reference/legend-text-and-style/
func (c ImageCharts) Chdls(value string) ImageCharts {
	return c.with("chdls", value)
}

// Chg returns a copy of the chart with the "chg" parameter set.
//
// Solid or dotted grid lines. A dashed grid needs at least 1 pixel per dash or space on average.
//
// Reference: https://documentation.image-charts.com/reference/grid-lines/
func (c ImageCharts) Chg(value string) ImageCharts {
	return c.with("chg", value)
}

// Chco returns a copy of the chart with the "chco" parameter set.
//
// series colors.
//
// You can specify the colors of a specific series using the chco parameter. Format should be <series_2>,...,<series_m>, with each color in RRGGBB format hexadecimal number. The exact syntax and meaning can vary by chart type; see your specific chart type for details. Each entry in this string is an RRGGBB[AA] format hexadecimal number. If there are more series or elements in the chart than colors specified in your string, the API typically cycles through element colors from the start of that series (for elements) or for series colors from the start of the series list. Again, see individual chart documentation for details.
//
// Default value: F56991,FF9F80,FFC48C,D1F2A5,EFFAB4
//
// Reference: https://documentation.image-charts.com/bar-charts/#examples
func (c ImageCharts) Chco(value string) ImageCharts {
	return c.with("chco", value)
}

// Chtt returns a copy of the chart with the "chtt" parameter set.
//
// chart title. Each text between pipes holds at most 10,000 characters. The texts of chtt, chdl, chl and chxl hold at most 10,000 characters together that are not printable ASCII: accented letters, other scripts, emoji and line breaks.
//
// Reference: https://documentation.image-charts.com/reference/chart-title/
func (c ImageCharts) Chtt(value string) ImageCharts {
	return c.with("chtt", value)
}

// Chts returns a copy of the chart with the "chts" parameter set.
//
// chart title colors and font size.
//
// Format should be "<color>,<font_size>[,<opt_alignment>,<opt_font_family>,<opt_font_style>]", opt_alignement is not supported.
//
// Reference: https://documentation.image-charts.com/reference/chart-title/
func (c ImageCharts) Chts(value string) ImageCharts {
	return c.with("chts", value)
}

// Chxt returns a copy of the chart with the "chxt" parameter set.
//
// Display values on your axis lines or change which axes are shown. At most 100 axes.
//
// Specify which axes you want (from: "x", "y", "t" and "r"). You can use several of them, separated by a coma; for example: "x,x,y,r". Order is important.
//
// Reference: https://documentation.image-charts.com/reference/chart-axis/#visible-axes
func (c ImageCharts) Chxt(value string) ImageCharts {
	return c.with("chxt", value)
}

// Chxl returns a copy of the chart with the "chxl" parameter set.
//
// Custom string axis labels on any axis. Each text between pipes holds at most 10,000 characters. The texts of chtt, chdl, chl and chxl hold at most 10,000 characters together that are not printable ASCII: accented letters, other scripts, emoji and line breaks. A radar draws a ring per label, completed with blanks up to the longest chd series minus its last value: at most 1,000 rings, and 100,000 ring corners with its spokes.
//
// Specify one parameter set for each axis that you want to label. Format "<axis_index>:|<label_1>|...|<label_n>|...|<axis_index>:|<label_1>|...|<label_n>". Separate multiple sets of labels using the pipe character ( | ).
//
// Reference: https://documentation.image-charts.com/reference/chart-axis/#custom-axis-labels
func (c ImageCharts) Chxl(value string) ImageCharts {
	return c.with("chxl", value)
}

// Chxs returns a copy of the chart with the "chxs" parameter set.
//
// Font size, color for axis labels, both custom labels and default label values. At most 100 styles, one per axis. Each number format after N holds at most 10,000 characters. An axis draws its format at each tick: at most 60,000 characters over all axes. A character in a font larger than 14 pixels counts once per 14 pixels of font size.
//
// You can specify the range of values that appear on each axis independently, using the chxr parameter. Note that this does not change the scale of the chart elements (use chds for that), only the scale of the axis labels.
//
// Reference: https://documentation.image-charts.com/reference/chart-axis/#axis-label-styles
func (c ImageCharts) Chxs(value string) ImageCharts {
	return c.with("chxs", value)
}

// Chm returns a copy of the chart with the "chm" parameter set.
//
// compound charts and line fills. Each marker text holds at most 10,000 characters. The last N marker of a series draws its type and text at each point of the series: at most 60,000 characters over all series. Each label counts 20 characters on top of its text. A character in a font larger than 14 pixels counts once per 14 pixels of font size.
//
// format should be either: - line fills (fill the area below a data line with a solid color): chm=<b_or_B>,<color>,<start_line_index>,<end_line_index>,<0> |...| <b_or_B>,<color>,<start_line_index>,<end_line_index>,<0> - line marker (add a line that traces data in your chart): chm=D,<color>,<series_index>,<which_points>,<width>,<opt_z_order> - Text and Data Value Markers: chm=N<formatting_string>,<color>,<series_index>,<which_points>,<width>,<opt_z_order>,<font_family>,<font_style>.
//
// Reference: https://documentation.image-charts.com/reference/compound-charts/
func (c ImageCharts) Chm(value string) ImageCharts {
	return c.with("chm", value)
}

// Chls returns a copy of the chart with the "chls" parameter set.
//
// line thickness and solid/dashed style. A dashed line needs at least 1 pixel per dash or space on average, and a line width at most 2 times its dash period. Dashed lines run through at most 1,000 points in total.
//
// Reference: https://documentation.image-charts.com/line-charts/#line-styles
func (c ImageCharts) Chls(value string) ImageCharts {
	return c.with("chls", value)
}

// Chl returns a copy of the chart with the "chl" parameter set.
//
// bar, pie slice, doughnut slice and polar slice chart labels. Each text between pipes holds at most 10,000 characters. The texts of chtt, chdl, chl and chxl hold at most 10,000 characters together that are not printable ASCII: accented letters, other scripts, emoji and line breaks. A QR code or a Graphviz chart reads chl as its data, without these limits. A Graphviz chart has its own limits on the DOT source: at most 50,000 characters and 6 levels of braces, 200 nodes and 400 edges. These engines take fewer: neato 70 nodes and 200 edges, twopi 70 nodes and 200 edges, osage 75 nodes and 200 edges, fdp 60 nodes and 200 edges, circo 55 nodes and 110 edges. These graph attributes take a plain decimal number: mclimit from 0 to 5; maxiter from 0 to 1,000; normalize from -100,000,000,000 to 100,000,000,000 (or true, false, yes, no); esep at least 0; dpi at least 0; resolution at least 0. A PNG of more than 16,000,000 pixels, a graph that draws more than 20,000 characters of text, or a line of more than 500 characters is refused: request the SVG output with `chof=.svg` to lift these three.
//
// If specified it will override "chdl" values.
//
// Reference: https://documentation.image-charts.com/reference/chart-label/
func (c ImageCharts) Chl(value string) ImageCharts {
	return c.with("chl", value)
}

// Chlps returns a copy of the chart with the "chlps" parameter set.
//
// Position and style of labels on data.
//
// Reference: https://documentation.image-charts.com/reference/chart-label/#positionning-and-formatting
func (c ImageCharts) Chlps(value string) ImageCharts {
	return c.with("chlps", value)
}

// Chma returns a copy of the chart with the "chma" parameter set.
//
// chart margins.
//
// Reference: https://documentation.image-charts.com/reference/chart-margin/
func (c ImageCharts) Chma(value string) ImageCharts {
	return c.with("chma", value)
}

// Chdlp returns a copy of the chart with the "chdlp" parameter set.
//
// Position of the legend and order of the legend entries.
//
// Default value: r
//
// Reference: https://documentation.image-charts.com/reference/legend-text-and-style/
func (c ImageCharts) Chdlp(value string) ImageCharts {
	return c.with("chdlp", value)
}

// Chf returns a copy of the chart with the "chf" parameter set.
//
// Background Fills. At most 100 gradient stops over all fills.
//
// Default value: bg,s,FFFFFF
//
// Reference: https://documentation.image-charts.com/reference/background-fill/
func (c ImageCharts) Chf(value string) ImageCharts {
	return c.with("chf", value)
}

// Chbr returns a copy of the chart with the "chbr" parameter set.
//
// Bar corner radius. Display bars with rounded corner.
//
// Reference: https://documentation.image-charts.com/bar-charts/#rounded-bar
func (c ImageCharts) Chbr(value string) ImageCharts {
	return c.with("chbr", value)
}

// Chan returns a copy of the chart with the "chan" parameter set.
//
// gif configuration.
//
// Reference: https://documentation.image-charts.com/reference/animation/
func (c ImageCharts) Chan(value string) ImageCharts {
	return c.with("chan", value)
}

// Chli returns a copy of the chart with the "chli" parameter set.
//
// doughnut chart inside label. The inside label holds at most 3,000 characters.
//
// Reference: https://documentation.image-charts.com/pie-charts/#inside-label
func (c ImageCharts) Chli(value string) ImageCharts {
	return c.with("chli", value)
}

// Icac returns a copy of the chart with the "icac" parameter set.
//
// Image-Charts paid plan `account_id`.
//
// Reference: https://documentation.image-charts.com/enterprise/
func (c ImageCharts) Icac(value string) ImageCharts {
	return c.with("icac", value)
}

// Ichm returns a copy of the chart with the "ichm" parameter set.
//
// HMAC-SHA256 signature required to activate paid features.
//
// Reference: https://documentation.image-charts.com/enterprise/
func (c ImageCharts) Ichm(value string) ImageCharts {
	return c.with("ichm", value)
}

// Icff returns a copy of the chart with the "icff" parameter set.
//
// Default font family for all text from Google Fonts. Use same syntax as Google Font CSS API.
//
// How to use icff to define font family as Google Font : https://developers.google.com/fonts/docs/css2.
//
// Reference: https://documentation.image-charts.com/reference/chart-font/
func (c ImageCharts) Icff(value string) ImageCharts {
	return c.with("icff", value)
}

// Icfs returns a copy of the chart with the "icfs" parameter set.
//
// Default font style for all text.
//
// Reference: https://documentation.image-charts.com/reference/chart-font/
func (c ImageCharts) Icfs(value string) ImageCharts {
	return c.with("icfs", value)
}

// Iclocale returns a copy of the chart with the "iclocale" parameter set.
//
// localization (ISO 639-1).
func (c ImageCharts) Iclocale(value string) ImageCharts {
	return c.with("iclocale", value)
}

// Icretina returns a copy of the chart with the "icretina" parameter set.
//
// retina mode.
//
// Retina is a marketing term coined by Apple that refers to devices and monitors that have a resolution and pixel density so high — roughly 300 or more pixels per inch – that a person is unable to discern the individual pixels at a normal viewing distance. In order to generate beautiful charts for these Retina displays, Image-Charts supports a retina mode that can be activated through the icretina=1 parameter.
//
// Reference: https://documentation.image-charts.com/reference/retina/
func (c ImageCharts) Icretina(value string) ImageCharts {
	return c.with("icretina", value)
}

// Icqrb returns a copy of the chart with the "icqrb" parameter set.
//
// Background color for QR Codes.
//
// Default value: FFFFFF
//
// Reference: https://documentation.image-charts.com/qr-codes/#background-color
func (c ImageCharts) Icqrb(value string) ImageCharts {
	return c.with("icqrb", value)
}

// Icqrf returns a copy of the chart with the "icqrf" parameter set.
//
// Foreground color for QR Codes.
//
// Default value: 000000
//
// Reference: https://documentation.image-charts.com/qr-codes/#foreground-color
func (c ImageCharts) Icqrf(value string) ImageCharts {
	return c.with("icqrf", value)
}
