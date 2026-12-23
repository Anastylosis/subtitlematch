package subtitlematch

import "strings"

// languageWords are the most frequent words of each language, most frequent first.
// Lists of about one length make the shares comparable. Counted in sentences of Tatoeba;
// see docs/design.md.
var languageWords = map[string][]string{
	"en": strings.Fields(`the to i a is you of in it this for was he my that have we his on at are with me and not
		your will be as him do there what by all from don't had has can like up out go her time
		no when an if were about our very i'm how but please one good here come yes oh so know
		just yeah`),
	"es": strings.Fields(`de la el a que no en es un él se me una por los su ella mi lo con las y está para le más
		al qué te del yo este tiene esta muy si tu como fue ha casa son tengo estoy hay cuando
		pero estaba todo favor puede tiempo aquí puedo sus mucho dos hacer tan bien`),
	"pt": strings.Fields(`o de a que não é você eu um ele se uma para está em me ela com do por e no os mais da na
		meu as muito tem seu sua como foi minha estou isso à ao são este mas casa quando há
		estava esta pode tenho já aqui ser quem fazer vocês vai bem te tempo eles`),
	"fr": strings.Fields(`de la le il je à est pas un les que a ne tu vous en ce une pour elle dans nous des j'ai
		du et son au plus c'est me mon se suis cette qui avec sont sa sur fait moi tout si lui
		était par qu'il y faire te ma n'est très on bien temps ils ses être`),
	"de": strings.Fields(`ich ist sie die er der nicht das zu du es ein in hat den eine auf und habe mit wir sich
		mir wie war von dass einen was an mich als dem sind im für kann um haben aus sein so
		wenn ihr meine mein nach bin wird man sehr dich ihn hast noch bitte seine uns dir diese`),
	"it": strings.Fields(`è non di la il a che un sono io in ha per una mi ho le i lui si con e da lei questo più
		questa mio del come lo molto ci al mia cosa suo ti era sei sua alla me se gli essere
		casa fare della sta mai hai noi loro tu qui così perché fatto voglio`),
	"nl": strings.Fields(`ik de is het een je niet dat in hij van zijn te heb ze mijn op heeft was we wat met voor
		ben er en aan u me om naar kan dit haar geen als hebben wil deze mij uit hem jullie die
		zal maar moet dan zou doen nog weet veel waar zo zij hoe hier gaan goed`),
	"pl": strings.Fields(`nie się jest w to na do że z czy co i jak on o mi mnie ma po za tego jestem ten bardzo
		ona mam są był tak tym od już jego jesteś ci go kiedy jej dla ale mogę mój domu być może
		tylko było chcę tu będzie proszę nigdy pan gdzie cię ta jeszcze coś przez zrobić`),
	"cs": strings.Fields(`se je to jsem na že si v co mi s a jsi do mě byl o už z jak má jsme není jsou za proč
		mám by ti tak rád řekl měl bych pro ještě ten ho ve jste kdo tam ale k když tu tady aby
		kde jako než nikdy být nic velmi bude tě můj mu jeho`),
	"sk": strings.Fields(`je sa som to si na v že čo a ako nie sú mi ste má do by o po prečo mám veľmi sme kde z s
		bol ti rád tu kto ma ja už toto všetko za ťa ho môj dnes bola jej aby máš prosím pre
		ešte nič moja vás chcem vám povedal koľko neviem mu byť zajtra`),
	"sv": strings.Fields(`jag är det inte att du en på har i han var vi här mig hon för den om med till och kan
		ett vad dig som de av min ni kommer hur vill sig så skulle ska mycket göra honom måste
		tycker hade där din ut ha vet nu vara alla när varför man behöver gå ingen oss bara`),
	"da": strings.Fields(`er jeg i at en har det ikke du han til på for og var et med der mig kan af hun den vi
		min de dig vil hvad om så ved hvor som her meget blev sig ham din sin denne alle skal
		være havde dette dag går lide fra noget godt ud os mange op man have end`),
	"no": strings.Fields(`jeg er det ikke du i å en har på han til meg og med hun for var av vi at som kan deg vil
		et så den hva de om dette min hvor seg denne noe skal må ha veldig ble hadde vet kommer
		liker oss gjøre når være ham ut fra noen mye din går her dere dag`),
	"fi": strings.Fields(`on hän ei en että ole se minä oli ja olen mitä sinä tämä minun kuin sinun hänen niin sen
		kun ovat minulle minulla olet onko minua voi sitä he jos paljon nyt kaikki koskaan vain
		älä ollut et todella olla me hyvin mutta miksi tehdä siitä sinua täällä mitään tuo
		täytyy kuinka kanssa joka miten tämän olisi hyvä haluan`),
	"tr": strings.Fields(`bir o bu için çok onun ben var onu i ne ve kadar daha her iyi bana zaman benim ona şey
		değil mi etti ile lütfen olduğunu mı onlar beni gibi en hiç yok önce sanırım biz
		istiyorum nasıl hakkında biraz dün olarak sonra sana yeni büyük iki gün fazla burada
		şimdi yardım sadece oldu senin saat kız de gece`),
	"hu": strings.Fields(`a az nem hogy egy van ez meg volt és is már ezt el nagyon még ha kell ne én csak vagy
		azt nekem most vagyok ki mint mi itt ő sem mit jó minden nincs te miért mindig de ma sok
		olyan neked úgy amit jól tudom lesz lehet nagy volna hol két neki új be fel ember tegnap`),
	"ro": strings.Fields(`să a de nu este în o am la că un și cu pe ce mai sunt pentru se asta el te fost ai e mi
		din mă au s lui i care ea trebuie fi ar va are foarte ei l meu era pot când ca mea îmi
		acest ne mult voi eu spus făcut această dacă face ți`),
	"id": strings.Fields(`aku tidak yang di dia saya itu ini kamu apa akan ada dengan bisa ke adalah dan kita
		untuk kami dari sudah apakah pergi ingin mereka orang anda bahasa tahu suka lebih hari
		sangat makan kau harus dalam sedang punya anak mana pada banyak sini jangan tahun semua
		buku benar pernah mau bukan seorang lagi rumah masih melihat siapa baik`),
	"vi": strings.Fields(`tôi không có bạn là đã ấy anh một của đi đó cô làm người ta sẽ ở chúng này nói thể được
		cho đang gì phải với đến biết cái muốn trong rất con vào thích nhà ra nào nó để họ việc
		đây và về bị mình khi những tiếng ăn điều giờ học lại ai nhiều thấy`),
	"ca": strings.Fields(`la el no de a és que un en va per una i els les ha al amb em vaig més es ell hi ella ho
		del com molt està què meu si li fer això he aquest aquesta fa té ser tot són quan dir
		meva puc seva jo tinc et seu qui vull però cap ja mai era`),
	"gl": strings.Fields(`a o que non é de un e os unha en do as se para por máis da el ao está no meu son na ela
		á hai ten súa miña seu con teño como moi cando este esta me todo foi eu pero quen facer
		ser dos teu moito aquí mañá vida pode nada estou só tempo sen casa`),
	"hr": strings.Fields(`je se u sam ne da li na to što mi i su nije on za si od ti ja te smo me s ona gdje ovo
		će mogu nisam bio ću kako tko bi dobro o ima moja moj ga imam više koji danas još bila
		kada zašto sve uvijek želim vrijeme jako koliko svoje nego bih jesi biti`),
	"sl": strings.Fields(`je sem ne v se govorite in govoriš to da na kaj so zelo si ni za govorim mi lahko glavno
		bi ki ime me jaz kako koliko moj ima moja moje danes iz bil ta kot zakaj vse jezik on
		kje ona bo še ti po dan bila z ga vedno živi nikoli imam s ste prosim če kdaj`),
	"lt": strings.Fields(`aš tu jis yra ar kad tai ji man mes į jūs mano ir su savo buvo ką iš jie labai kaip kas
		tau jo ne tą čia tavo taip turi mane apie kur dar daug kodėl jį už jos reikia to jau tik
		per dabar nori gali bet jam kada esu noriu jūsų tave nieko nors tomui nuo mūsų`),
	"lv": strings.Fields(`ir es man vai tu to tas ka viņš nav par bija ar esmu viņa kā ko tā un no mēs tev uz kas
		ļoti mani jūs lai viņi tik daudz esi kāpēc viņam mums būt savu viņu bet patīk ne var
		pārāk tevi ja tikai kaut jums šī darīt neesmu lūdzu kur nepatīk jau mana kad šeit nevaru
		šodien`),
	"et": strings.Fields(`on ma ei sa ta kas see et seda me kui oma olen mul oli ole mu ja mulle keelt väga ära
		mida minu pole oled mis nad miks kõik selle mind kus tahan te midagi siin sulle meeldib
		sul su sinu kes kuidas veel palju nii teie sind koer tema palun teha hea ema ütles räägi
		täna keegi ilus`),
	"ms": strings.Fields(`saya tidak yang awak dia di itu ini akan untuk anda apa dengan ke kita dan telah boleh
		pergi kami dalam tahu ada kamu adalah orang adakah hari sedang perlu mereka mahu kepada
		pada lagi rumah sudah makan seorang tak bahasa dari lebih bukan sangat bahawa semua suka
		sini pernah kerana mana jangan mempunyai satu daripada perkara datang dapat beliau`),
	"tl": strings.Fields(`ang sa ng po na ko mga hindi si ako mo ni ba ito may siya niya ka ay ninyo akong gusto
		kung at nang iyon iyan isang para wala kong pong alam lang kayo kailangan ano pa akin
		lahat kami namin tayo siyang natin araw huwag kanyang mas walang sila nila gawin dapat
		bang bakit isa bahay mong kay`),
	"is": strings.Fields(`að ég er í ekki á það hann þú við hún til og var þetta mér sem af fyrir með eru um þér
		en hvað mig fara honum því hefur þig eftir vera mjög svo gera ertu ert minn verður þau
		eins hef hans þegar út þessi frá hver okkar hafa hverju aftur vel get hvernig ef sér mun
		getur`),
	"eu": strings.Fields(`da ez dut bat du egin zuen zen naiz nire dago nahi eta bere duzu hau hori egiten zer
		izan behar zure dira hitz ari esan zara nuen asko joan oso baino hemen ezin ni ditut al
		urte nintzen non dute uste gaur ikusi nik maite ditu ahal nago dugu zenbat zein ondo
		egon mesedez bizi gustatzen etorri ere utzi`),
	"la": strings.Fields(`est non in thomas et sunt mihi esse me sum ad quid hoc te ubi quam cum tibi ut hic es de
		se id eum didymus mea quod cur habet haec erat meus qui nihil valde sed eius quis ex a
		nunc quot thoman thōmās num ea ego si omnes estne thomae eam volo quae dixit linguam
		meum placet domum`),
	"eo": strings.Fields(`la mi estas li ne vi al en de ŝi ĉu ni por ke mia kaj tiu estis ĉi havas pli povas pri
		min tio kiel ili kun da ol kiu oni kiam tre via se lia per lin kion el vin sed je sian
		devas sur tiun plej dum volas tie sia pro mian ĝin ĝi ŝatas tion bone`),
	"af": strings.Fields(`nie ek is het die n jy my dit ons te om hy jou van vir in sy wat was sal gaan kan
		hierdie wil hulle moet baie met op haar doen en weet hoe as hom wees oor dat maak daar
		hou waar toe kom se werk praat aan na so word by sê iets hier u bly net`),
}

// neighbours are the languages DetectLanguage does not report. Without them their
// texts would pass for one of the others.
var neighbours = wordSet(`ca gl hr sl lt lv et ms tl is eu la eo af`)
